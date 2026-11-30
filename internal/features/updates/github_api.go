package updates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GitHubURL is GitHub's API.
const GitHubURL = "https://api.github.com"

// The most a release file can be: the AppImage, the biggest, is about 130 MB.
const maxAsset = 1 << 30

// How long asking for the newest release may take, and a whole download.
const (
	askFor      = 20 * time.Second
	downloadFor = 30 * time.Minute
)

// GitHub reads a repository's releases, owner/name, from GitHub's API. It needs no token: the releases are public.
type GitHub struct {
	api    string
	repo   string
	client *http.Client
}

// NewGitHub returns the releases of repo, such as JasonPKnoll/utanabi, from the API at api.
func NewGitHub(api, repo string, client *http.Client) *GitHub {
	return &GitHub{api: strings.TrimSuffix(api, "/"), repo: repo, client: client}
}

// Latest returns the newest release that isn't a draft or a pre-release.
func (g *GitHub) Latest(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, askFor)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.api+"/repos/"+g.repo+"/releases/latest", nil)
	if err != nil {
		return Release{}, fmt.Errorf("updates: request not made (%v)", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := g.client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("updates: releases not reached (%v)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("updates: releases not read (status %d)", resp.StatusCode)
	}
	var body struct {
		Tag    string `json:"tag_name"`
		URL    string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&body); err != nil {
		return Release{}, fmt.Errorf("updates: release not read (%v)", err)
	}
	r := Release{Version: strings.TrimPrefix(body.Tag, "v"), URL: body.URL, Assets: map[string]Asset{}}
	for _, a := range body.Assets {
		r.Assets[a.Name] = Asset{URL: a.URL, Size: a.Size}
	}
	return r, nil
}

// Download fetches the asset into dir and checks it against the release's .sha256 for it. A file that doesn't match
// is removed.
func (g *GitHub) Download(ctx context.Context, release Release, name, dir string, progress func(done int64)) (
	string, error,
) {
	ctx, cancel := context.WithTimeout(ctx, downloadFor)
	defer cancel()
	asset, ok := release.Assets[name]
	sum, okSum := release.Assets[name+".sha256"]
	if !ok || !okSum {
		return "", fmt.Errorf("%w (%s)", errNoFile, name)
	}
	want, err := g.checksum(ctx, sum.URL)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("updates: download folder not made (%v)", err)
	}
	path := filepath.Join(dir, filepath.Base(name))
	if err := g.fetch(ctx, asset.URL, path, want, progress); err != nil {
		return "", errors.Join(err, removeIfThere(path))
	}
	return path, nil
}

func (g *GitHub) checksum(ctx context.Context, url string) (string, error) {
	resp, err := g.get(ctx, url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return "", fmt.Errorf("updates: checksum not read (%v)", err)
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 || len(fields[0]) != 64 {
		return "", errors.New("updates: the release's checksum isn't a SHA-256")
	}
	return strings.ToLower(fields[0]), nil
}

func (g *GitHub) fetch(ctx context.Context, url, path, want string, progress func(done int64)) error {
	resp, err := g.get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("updates: download not saved (%v)", err)
	}
	h := sha256.New()
	counted := &counter{report: progress}
	_, copyErr := io.Copy(io.MultiWriter(f, h, counted), io.LimitReader(resp.Body, maxAsset))
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return fmt.Errorf("updates: download not saved (%v)", err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("updates: the download isn't the release's file (SHA-256 %s, want %s)", got, want)
	}
	return nil
}

func (g *GitHub) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("updates: request not made (%v)", err)
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("updates: download not reached (%v)", err)
	}
	if resp.StatusCode != http.StatusOK {
		closeErr := resp.Body.Close()
		return nil, errors.Join(fmt.Errorf("updates: download refused (status %d)", resp.StatusCode), closeErr)
	}
	return resp, nil
}

// counter reports how many bytes have gone through it.
type counter struct {
	done   int64
	report func(int64)
}

func (c *counter) Write(p []byte) (int, error) {
	c.done += int64(len(p))
	if c.report != nil {
		c.report(c.done)
	}
	return len(p), nil
}

func removeIfThere(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("updates: bad download not removed (%v)", err)
	}
	return nil
}
