package translations

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/logger"
)

// The local model is Liquid AI's LFM2-350M-ENJP-MT, a small model made only to translate between Japanese and
// English, run by the server program of llama.cpp. Both are downloaded from where their makers publish them, pinned
// to one release and checked against its SHA-256 before anything is kept or run.
const (
	llamaBuild = "b12855"
	localName  = "LFM2-350M-ENJP-MT"
	modelFile  = "LFM2-350M-ENJP-MT-Q4_K_M.gguf"
	modelURL   = "https://huggingface.co/LiquidAI/LFM2-350M-ENJP-MT-GGUF/resolve/" +
		"889c88c3d3681b4f342ae210a1d2a1369aba0e10/" + modelFile
	modelSHA256 = "574ef7980dd20d69b494bce82565db5f25124d404be02052bbca62277d33077b"
	modelSize   = 229310240
)

// The local model is started when a song is first translated, and stopped once it has had nothing to do for a while,
// so it holds no memory between songs.
const (
	installTimeout = 30 * time.Minute
	startTimeout   = time.Minute
	idleFor        = 5 * time.Minute
	// fileMax is the most an archive's one file can unpack to: llama.cpp's largest library is far smaller.
	fileMax = 512 << 20
)

// download is a file to fetch: where it is, its SHA-256, and its size in bytes.
type download struct {
	url    string
	sha256 string
	size   int64
}

// runtimeFor is the llama.cpp release for a platform, and false for one it has none for, such as the phones.
func runtimeFor(goos, goarch string) (download, bool) {
	base := "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaBuild + "/llama-" + llamaBuild + "-bin-"
	switch goos + "/" + goarch {
	case "darwin/arm64":
		return download{base + "macos-arm64.tar.gz",
			"46161f3ca4fa64a0327815380b2d49b514051352971f88befb582873118cffce", 16968094}, true
	case "darwin/amd64":
		return download{base + "macos-x64.tar.gz",
			"3a19046d41a816e5e12881700e389eecbd41c3bcddfb0eb38689ec09b00db7c5", 12700222}, true
	case "linux/amd64":
		return download{base + "ubuntu-x64.tar.gz",
			"597cf9741864b0290ec966aa79787b31581f157e12b6d0bf38c39272ff1dd900", 23598477}, true
	case "linux/arm64":
		return download{base + "ubuntu-arm64.tar.gz",
			"ea176e8102943465161a3550230165873ab4b5c61cc756f754eabecd22245f20", 19139117}, true
	case "windows/amd64":
		return download{base + "win-cpu-x64.zip",
			"1779f4a2536035a2e0e83d8c405705dc335e656962da28ad0e2696563c4d9959", 25421182}, true
	case "windows/arm64":
		return download{base + "win-cpu-arm64.zip",
			"07597ba149729a83494a765c9f4b6ea786bfca18e3932b6f396a6eb5f0073d82", 13445574}, true
	}
	return download{}, false
}

// glibcLoader is the file Linux needs to run llama.cpp's programs, which are built against glibc. A minimal system,
// such as the server's container image, has none, and can't run them.
func glibcLoader(goarch string) string {
	if goarch == "arm64" {
		return "/lib/ld-linux-aarch64.so.1"
	}
	return "/lib64/ld-linux-x86-64.so.2"
}

// LocalLlama is the local model on this machine, kept in its own folder in the data folder.
type LocalLlama struct {
	dir     string
	runtime download
	ok      bool
	model   download
	client  *http.Client
	// done counts the bytes downloaded by the install under way.
	done atomic.Int64

	mu         sync.Mutex
	installing bool
	lastErr    string
	server     *exec.Cmd
	exited     chan struct{}
	base       string
	busy       int
	idle       *time.Timer
}

// NewLocalLlama returns the local model kept in dir, downloading with client. It can run here when llama.cpp has a
// release for this platform and, on Linux, the system has glibc.
//
// dir is made absolute first: the model's server runs in its own folder, so a relative path to it, or to the model,
// would be looked for inside that folder and not found (a server started with UTANABI_DATA_DIR=data).
func NewLocalLlama(dir string, client *http.Client) (*LocalLlama, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("translations: model folder not found (%v)", err)
	}
	rt, ok := runtimeFor(runtime.GOOS, runtime.GOARCH)
	if ok && runtime.GOOS == "linux" {
		if _, err := os.Stat(glibcLoader(runtime.GOARCH)); err != nil {
			ok = false
		}
	}
	return &LocalLlama{dir: abs, runtime: rt, ok: ok, client: client,
		model: download{modelURL, modelSHA256, modelSize}}, nil
}

func (l *LocalLlama) Name() string { return localName }

func (l *LocalLlama) binDir() string    { return filepath.Join(l.dir, "llama-"+llamaBuild) }
func (l *LocalLlama) modelPath() string { return filepath.Join(l.dir, modelFile) }
func (l *LocalLlama) marker() string    { return filepath.Join(l.dir, "installed") }

func (l *LocalLlama) serverPath() string {
	name := "llama-server"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(l.binDir(), name)
}

// installed reports whether the install finished: its marker, written last, names this release and model.
func (l *LocalLlama) installed() bool {
	b, err := os.ReadFile(l.marker())
	return err == nil && strings.TrimSpace(string(b)) == llamaBuild+" "+modelSHA256
}

func (l *LocalLlama) Status() Local {
	l.mu.Lock()
	defer l.mu.Unlock()
	return Local{
		Supported:  l.ok,
		Size:       l.runtime.size + l.model.size,
		Installed:  l.ok && !l.installing && l.installed(),
		Installing: l.installing,
		Done:       l.done.Load(),
		Error:      l.lastErr,
	}
}

func (l *LocalLlama) Install(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.ok || l.installing || l.installed() {
		return nil
	}
	l.installing, l.lastErr = true, ""
	l.done.Store(0)
	// The install outlives the call that asked for it, so it keeps the call's logger but not its cancellation.
	bg := context.WithoutCancel(ctx)
	go func() {
		err := l.install(bg)
		l.mu.Lock()
		defer l.mu.Unlock()
		l.installing = false
		if err != nil {
			l.lastErr = "The download didn't finish. Check the connection and try again."
			logger.From(bg).ErrorContext(bg, "translation model not installed", logger.Err(err))
			return
		}
		logger.From(bg).InfoContext(bg, "translation model installed", slog.String("model", localName))
	}()
	return nil
}

func (l *LocalLlama) install(ctx context.Context) (err error) {
	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	if err := os.MkdirAll(l.dir, 0o700); err != nil {
		return fmt.Errorf("translations: folder not made (%v)", err)
	}
	archive := filepath.Join(l.dir, "runtime.download")
	unpacked := l.binDir() + ".new"
	defer func() {
		// The archive and a half-unpacked folder are only for the install: gone either way.
		if rmErr := os.RemoveAll(archive); rmErr != nil {
			err = errors.Join(err, fmt.Errorf("translations: download not cleaned up (%v)", rmErr))
		}
		if rmErr := os.RemoveAll(unpacked); rmErr != nil {
			err = errors.Join(err, fmt.Errorf("translations: folder not cleaned up (%v)", rmErr))
		}
	}()
	if err := l.fetch(ctx, l.runtime, archive); err != nil {
		return err
	}
	if err := unpack(archive, unpacked, strings.HasSuffix(l.runtime.url, ".zip")); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(unpacked, filepath.Base(l.serverPath()))); err != nil {
		return errors.New("translations: the llama.cpp release has no server program")
	}
	if err := os.RemoveAll(l.binDir()); err != nil {
		return fmt.Errorf("translations: old program not removed (%v)", err)
	}
	if err := os.Rename(unpacked, l.binDir()); err != nil {
		return fmt.Errorf("translations: program not kept (%v)", err)
	}
	if err := l.fetch(ctx, l.model, l.modelPath()+".download"); err != nil {
		return err
	}
	if err := os.Rename(l.modelPath()+".download", l.modelPath()); err != nil {
		return fmt.Errorf("translations: model not kept (%v)", err)
	}
	if err := os.WriteFile(l.marker(), []byte(llamaBuild+" "+modelSHA256+"\n"), 0o600); err != nil {
		return fmt.Errorf("translations: install not marked done (%v)", err)
	}
	return nil
}

// fetch downloads d to dest, counting its bytes, and keeps it only when its SHA-256 is the one pinned.
func (l *LocalLlama) fetch(ctx context.Context, d download, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.url, nil)
	if err != nil {
		return fmt.Errorf("translations: download not started (%v)", err)
	}
	res, err := l.client.Do(req)
	if err != nil {
		return fmt.Errorf("translations: download failed (%v)", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("translations: download refused (status %d)", res.StatusCode)
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("translations: download not saved (%v)", err)
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h, counter{&l.done}), io.LimitReader(res.Body, d.size+1))
	closeErr := f.Close()
	var bad error
	switch {
	case copyErr != nil:
		bad = fmt.Errorf("translations: download cut short (%v)", copyErr)
	case closeErr != nil:
		bad = fmt.Errorf("translations: download not saved (%v)", closeErr)
	case n != d.size || hex.EncodeToString(h.Sum(nil)) != d.sha256:
		bad = fmt.Errorf("translations: download isn't the pinned file (%s)", path.Base(d.url))
	default:
		return nil
	}
	if err := os.Remove(dest); err != nil {
		return errors.Join(bad, fmt.Errorf("translations: bad download not removed (%v)", err))
	}
	return bad
}

// counter adds what's written through it to n.
type counter struct{ n *atomic.Int64 }

func (c counter) Write(p []byte) (int, error) {
	c.n.Add(int64(len(p)))
	return len(p), nil
}

// keep is whether an archive's file is one the server program needs: the program, its libraries, and the licence.
func keep(name string) bool {
	switch {
	case name == "llama-server", name == "llama-server.exe", name == "LICENSE":
		return true
	case strings.HasPrefix(name, "lib") && (strings.Contains(name, ".dylib") || strings.Contains(name, ".so")):
		return true
	case strings.HasSuffix(name, ".dll"):
		return true
	}
	return false
}

// unpack puts the server program and its libraries from the archive into dir, flat. It takes only plain files and
// links to a file beside them, by name, so nothing in the archive can write outside dir.
func unpack(archive, dir string, isZip bool) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("translations: folder not cleared (%v)", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("translations: folder not made (%v)", err)
	}
	if isZip {
		return unzip(archive, dir)
	}
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("translations: archive not opened (%v)", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("translations: archive not read (%v)", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("translations: archive not read (%v)", err)
		}
		name := path.Base(h.Name)
		if !keep(name) {
			continue
		}
		switch h.Typeflag {
		case tar.TypeReg:
			if err := writeFile(filepath.Join(dir, name), tr, 0o700); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if h.Linkname != path.Base(h.Linkname) || h.Linkname == ".." || !keep(h.Linkname) {
				return fmt.Errorf("translations: archive links outside its folder (%s)", h.Name)
			}
			if err := os.Symlink(h.Linkname, filepath.Join(dir, name)); err != nil {
				return fmt.Errorf("translations: link not made (%v)", err)
			}
		}
	}
}

func unzip(archive, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("translations: archive not read (%v)", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		name := path.Base(f.Name)
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() || !keep(name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("translations: archive not read (%v)", err)
		}
		err = writeFile(filepath.Join(dir, name), rc, 0o700)
		closeErr := rc.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return fmt.Errorf("translations: archive not read (%v)", closeErr)
		}
	}
	return nil
}

func writeFile(dest string, r io.Reader, mode os.FileMode) error {
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("translations: file not unpacked (%v)", err)
	}
	n, err := io.Copy(f, io.LimitReader(r, fileMax+1))
	closeErr := f.Close()
	switch {
	case err != nil:
		return fmt.Errorf("translations: file not unpacked (%v)", err)
	case n > fileMax:
		return fmt.Errorf("translations: archive file too large (%s)", filepath.Base(dest))
	case closeErr != nil:
		return fmt.Errorf("translations: file not unpacked (%v)", closeErr)
	}
	return nil
}

func (l *LocalLlama) Remove(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.installing {
		return errInstalling
	}
	if err := l.stopLocked(); err != nil {
		return err
	}
	l.lastErr = ""
	if err := os.RemoveAll(l.dir); err != nil {
		return fmt.Errorf("translations: model not removed (%v)", err)
	}
	return nil
}

func (l *LocalLlama) Translate(ctx context.Context, lines []string) ([]English, error) {
	base, err := l.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer l.release(ctx)
	// The model card's own settings for translating.
	chat := &ChatServer{base: base + "/v1", model: localName, mode: ModeLine, client: l.client, name: localName,
		extra: map[string]any{"top_p": 1.0, "min_p": 0.1, "repeat_penalty": 1.05}}
	return chat.Translate(ctx, lines)
}

// acquire starts the model's server when it isn't running, and keeps it from stopping until release.
func (l *LocalLlama) acquire(ctx context.Context) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.ok || l.installing || !l.installed() {
		return "", errNotInstall
	}
	if l.server == nil {
		if err := l.startLocked(ctx); err != nil {
			return "", err
		}
	}
	l.busy++
	if l.idle != nil {
		l.idle.Stop()
	}
	return l.base, nil
}

func (l *LocalLlama) release(ctx context.Context) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.busy--
	if l.busy == 0 && l.server != nil {
		bg := context.WithoutCancel(ctx)
		l.idle = time.AfterFunc(idleFor, func() { l.stopIfIdle(bg) })
	}
}

// stopIfIdle runs on a timer, so the one place a failure to stop goes is the log.
func (l *LocalLlama) stopIfIdle(ctx context.Context) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.busy > 0 {
		return
	}
	if err := l.stopLocked(); err != nil {
		logger.From(ctx).WarnContext(ctx, "translation model not stopped", logger.Err(err))
	}
}

// startLocked runs the model's server on a free port of 127.0.0.1, and waits until it says it's ready.
func (l *LocalLlama) startLocked(ctx context.Context) error {
	port, err := freePort(ctx)
	if err != nil {
		return err
	}
	// The server runs on after the call that started it, until it's idle, so it isn't tied to the call's context.
	// The program is the one this app unpacked into its own folder after checking its SHA-256, and every argument is
	// the app's own.
	cmd := exec.Command(l.serverPath(), //nolint:noctx,gosec // stopped by stopLocked, not a call's context; see above.
		"--model", l.modelPath(), "--host", "127.0.0.1", "--port", strconv.Itoa(port),
		"--ctx-size", "4096", "--parallel", strconv.Itoa(linesAtATime), "--no-webui", "--offline", "--log-disable")
	cmd.Dir = l.binDir()
	if runtime.GOOS == "linux" {
		cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+l.binDir())
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("translations: model not started (%v)", err)
	}
	exited := make(chan struct{})
	go func() {
		// Its exit is only news while it's meant to be running, which ready below watches for; a stop kills it.
		if err := cmd.Wait(); err != nil {
			logger.From(ctx).DebugContext(ctx, "translation model stopped", logger.Err(err))
		}
		close(exited)
	}()
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	if err := l.ready(ctx, base, exited); err != nil {
		if killErr := kill(cmd); killErr != nil {
			return errors.Join(err, killErr)
		}
		<-exited
		return err
	}
	l.server, l.exited, l.base = cmd, exited, base
	go func() {
		<-exited
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.server == cmd {
			l.server, l.base = nil, ""
		}
	}()
	return nil
}

// ready waits for the model's server to answer its health check, which it does once the model is loaded.
func (l *LocalLlama) ready(ctx context.Context, base string, exited <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)
		if err != nil {
			return fmt.Errorf("translations: model not checked (%v)", err)
		}
		if res, err := l.client.Do(req); err == nil {
			closeErr := res.Body.Close()
			if res.StatusCode == http.StatusOK && closeErr == nil {
				return nil
			}
		}
		select {
		case <-exited:
			return errors.New("translations: model stopped as it started")
		case <-ctx.Done():
			return fmt.Errorf("translations: model didn't start in time (%v)", ctx.Err())
		case <-tick.C:
		}
	}
}

// Close stops the model's server, when the app quits.
func (l *LocalLlama) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.stopLocked()
}

func (l *LocalLlama) stopLocked() error {
	if l.idle != nil {
		l.idle.Stop()
		l.idle = nil
	}
	if l.server == nil {
		return nil
	}
	err := kill(l.server)
	l.server, l.base = nil, ""
	return err
}

var errInstalling = errors.New("translations: the model is still being installed")

func freePort(ctx context.Context) (int, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("translations: no free port (%v)", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if closeErr := ln.Close(); closeErr != nil || !ok {
		return 0, fmt.Errorf("translations: no free port (%v)", closeErr)
	}
	return addr.Port, nil
}

// kill stops the model's server. One that has stopped already is as good.
func kill(cmd *exec.Cmd) error {
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("translations: model not stopped (%v)", err)
	}
	return nil
}
