// Package translations puts a song's lines into English sentences with a translation model: the small model the app
// installs and runs on this machine, a translation service with a key (DeepL, or a hosted AI model), or a model server
// of your own. On a server, an admin chooses what translates for everyone, and anyone can choose a service of their
// own with their own key, which no one else can read back, admins included. Each song is translated once and kept, so it's
// the same every time it's read. The translations are a model's, and always say so: they're stored as the AI's and
// name the model that wrote them.
package translations

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

// The engines that can translate. EngineOff is no engine: translation is off.
const (
	EngineOff    = ""
	EngineLocal  = "local"
	EngineServer = "server"
	// EngineService is a translation service with a key, one of Services.
	EngineService = "service"
)

// How a model server is asked. ModeSong sends the whole song in one request and asks for a literal and a natural
// translation of each line, which a chat model does well. ModeLine sends one line at a time and takes the one
// translation back, for a translation model that does a line at a time.
const (
	ModeSong = "song"
	ModeLine = "line"
)

// Line is one of a song's lines to translate.
type Line struct {
	ID       int64
	Position int
	Text     string
}

// English is a line's translation: Natural reads as fluent English, and Literal follows the Japanese words and their
// order. A model that gives one translation gives it as Natural, and Literal is empty.
type English struct {
	Natural string `json:"natural"`
	Literal string `json:"literal"`
}

// LineEnglish is a line's English, by the line's position in the song.
type LineEnglish struct {
	Position int `json:"position"`
	English
}

// SongEnglish is a song's translation: each translated line's English, and the model that wrote it. Lines is empty
// for a song not translated yet.
type SongEnglish struct {
	SongID int64         `json:"songId"`
	Model  string        `json:"model"`
	Lines  []LineEnglish `json:"lines"`
}

// Settings is which engine translates, as kept. For a model server: its address (up to /v1), its model, how to ask
// it, and its API key when it needs one. For a service: which one, its model when it has models, and the key.
type Settings struct {
	Engine  string
	Service string
	URL     string
	Model   string
	Mode    string
	Key     redact.Secret
}

// ServiceSettings is a translation service to use, as entered in Settings: which one, its model, and the key for it.
// An empty Key keeps the key kept before for the same service.
type ServiceSettings struct {
	Service string `json:"service"`
	Model   string `json:"model"`
	Key     string `json:"key"`
}

// ModelsQuery asks a service which models it has, with Key, or the key kept for it when Key is empty: your own when
// Own, else the one for everyone.
type ModelsQuery struct {
	Service string `json:"service"`
	Key     string `json:"key"`
	Own     bool   `json:"own"`
}

// ServerSettings is a model server to translate with, as entered in Settings. An empty Key keeps the key kept
// before, unless ClearKey.
type ServerSettings struct {
	URL      string `json:"url"`
	Model    string `json:"model"`
	Mode     string `json:"mode"`
	Key      string `json:"key"`
	ClearKey bool   `json:"clearKey"`
}

// Local is how far the local model is: whether this machine can run it, its download size, whether it's installed,
// and an install under way, with how many bytes of how many have come. Error is why the last install failed.
type Local struct {
	Supported  bool   `json:"supported"`
	Size       int64  `json:"size"`
	Installed  bool   `json:"installed"`
	Installing bool   `json:"installing"`
	Done       int64  `json:"done"`
	Error      string `json:"error"`
}

// Status says whether songs can be translated now and with what, for Settings and the song view. Engine and Model are
// what translates your songs, and Yours says it's a service of your own. CanManage is whether the caller can change
// what translates for everyone: anyone on the desktop and phone apps, an admin on a server. CanChoose is whether they
// can choose a service of their own, which is on a server only. No key is ever in it, only whether there is one.
type Status struct {
	Available bool          `json:"available"`
	Engine    string        `json:"engine"`
	Model     string        `json:"model"`
	Yours     bool          `json:"yours"`
	CanManage bool          `json:"canManage"`
	CanChoose bool          `json:"canChoose"`
	Local     Local         `json:"local"`
	Shared    SharedSummary `json:"shared"`
	Own       OwnSummary    `json:"own"`
	Services  []ServiceInfo `json:"services"`
}

// SharedSummary is what translates for everyone, as kept in Settings, without its key. Its address, how it's asked,
// and whether it has a key are only for whoever can change it.
type SharedSummary struct {
	Engine  string `json:"engine"`
	Service string `json:"service"`
	URL     string `json:"url"`
	Model   string `json:"model"`
	Mode    string `json:"mode"`
	HasKey  bool   `json:"hasKey"`
}

// OwnSummary is the caller's own service, without its key: only whether there is one. Service is empty for none.
type OwnSummary struct {
	Service string `json:"service"`
	Model   string `json:"model"`
	HasKey  bool   `json:"hasKey"`
}

// Saved is a line's English to keep, by the line's ID.
type Saved struct {
	LineID int64
	English
}

// Repository keeps the translations and the settings.
type Repository interface {
	// SongLines returns the song's lines in order, or fault.ErrNotFound when it isn't in the caller's library.
	SongLines(ctx context.Context, songID int64) ([]Line, error)
	// SongEnglish returns the song's AI translations, the newest for each line, or fault.ErrNotFound when the song
	// isn't in the caller's library.
	SongEnglish(ctx context.Context, songID int64) (SongEnglish, error)
	// SaveEnglish keeps the lines' English as model's, in place of any AI translation they had.
	SaveEnglish(ctx context.Context, model string, lines []Saved, now time.Time) error
	// Settings returns the engine settings for everyone: Engine is EngineOff when there are none.
	Settings(ctx context.Context) (Settings, error)
	// SaveSettings keeps s in place of the settings before. An engine of EngineOff deletes them. With keepKey, the
	// key kept before stays; otherwise s.Key replaces it, and an empty one deletes it.
	SaveSettings(ctx context.Context, s Settings, keepKey bool, now time.Time) error
	// Own returns the caller's own service: Engine is EngineService, or EngineOff when they have none.
	Own(ctx context.Context) (Settings, error)
	// SaveOwn keeps s, an EngineService, as the caller's own service. With keepKey, the key kept before stays.
	SaveOwn(ctx context.Context, s Settings, keepKey bool, now time.Time) error
	// ForgetOwn deletes the caller's own service and its key.
	ForgetOwn(ctx context.Context) error
}

// Model is a translation model, ready to be asked.
type Model interface {
	// Name is the model's name, which its translations are kept under.
	Name() string
	// Translate returns the English of each line, in the same order.
	Translate(ctx context.Context, lines []string) ([]English, error)
}

// LocalModel is the model the app installs and runs on this machine.
type LocalModel interface {
	Model
	Status() Local
	// Install downloads and checks the model and the program that runs it, in the background. It returns at once.
	Install(ctx context.Context) error
	// Remove deletes them, stopping the model if it's running.
	Remove(ctx context.Context) error
}

// Remote reaches the models that run elsewhere: a model server, or a translation service.
type Remote interface {
	// Model makes a Model that translates with s, an EngineServer or an EngineService.
	Model(s Settings) Model
	// Models lists the models of s.Service, an EngineService with its key.
	Models(ctx context.Context, s Settings) ([]string, error)
}

var (
	// errModel means the model's answer couldn't be read as a translation of each line.
	errModel = fault.Invalid("model", "answered with something that isn't a translation of each line; try again, "+
		"or use another model")
	// errServer means the model server couldn't be reached, or answered with an error. The adapter wraps it with what
	// went wrong.
	errServer = fault.Invalid("server", "couldn't be reached, or answered with an error; check its address, model, "+
		"and key, and that it's running")
	// errKey means the service refused the key.
	errKey = fault.Invalid("key", "was refused by the service; check it, or make a new one")
	// errBusy means the service turned the request away for now: too many requests, or no credit left.
	errBusy = fault.Invalid("service", "turned the request away: too many at once, or no credit left on the "+
		"account; try again later")
	errOff        = fault.Invalid("translation", "isn't set up; choose a translation model in Settings")
	errNoOwn      = fault.Invalid("own", "services are only for accounts on a server; choose one for this device")
	errNotLocal   = fault.Invalid("engine", "can't be the local model on this device; use a model server")
	errNotInstall = fault.Invalid("engine", "is the local model, which isn't installed yet")
	errService    = fault.Invalid("service", "must be one of the translation services listed")
)

// maxModels is the most models a service's list gives back; OpenRouter alone has hundreds.
const maxModels = 500

// checkLine is what a model server is asked to translate when it's saved, to check it answers.
const checkLine = "空が青い"

// longestSong is the most lines a song can send to a model at once.
const longestSong = 400

// Translator translates songs and keeps their English.
type Translator struct {
	repo   Repository
	local  LocalModel
	remote Remote
	// accounts is true in server mode, where only an admin manages what translates for everyone, and each account can
	// choose a service of its own.
	accounts bool
	now      func() time.Time
}

func NewTranslator(repo Repository, local LocalModel, remote Remote, accounts bool, now func() time.Time) *Translator {
	return &Translator{repo: repo, local: local, remote: remote, accounts: accounts, now: now}
}

// Status says what translates songs now.
func (t *Translator) Status(ctx context.Context) (Status, error) {
	s, err := t.repo.Settings(ctx)
	if err != nil {
		return Status{}, err
	}
	local := t.local.Status()
	st := Status{
		Engine:    s.Engine,
		CanManage: t.canManage(ctx) == nil,
		CanChoose: t.accounts,
		Local:     local,
		Services:  Services(),
		Shared:    SharedSummary{Engine: s.Engine, Service: s.Service, Model: s.Model},
	}
	if st.CanManage {
		st.Shared.URL, st.Shared.Mode, st.Shared.HasKey = s.URL, s.Mode, !s.Key.IsZero()
	}
	switch s.Engine {
	case EngineLocal:
		st.Available = local.Supported && local.Installed
		st.Model = t.local.Name()
	case EngineServer, EngineService:
		st.Available = true
		st.Model = t.remote.Model(s).Name()
	}
	if t.accounts {
		own, err := t.repo.Own(ctx)
		if err != nil {
			return Status{}, err
		}
		if own.Engine == EngineService {
			st.Own = OwnSummary{Service: own.Service, Model: own.Model, HasKey: !own.Key.IsZero()}
			if !own.Key.IsZero() {
				st.Available, st.Yours, st.Engine, st.Model = true, true, EngineService, t.remote.Model(own).Name()
			}
		}
	}
	return st, nil
}

// SongEnglish returns the song's English as kept, which is empty for a song not translated yet.
func (t *Translator) SongEnglish(ctx context.Context, songID int64) (SongEnglish, error) {
	if songID <= 0 {
		return SongEnglish{}, fault.Invalid("songId", "must be positive")
	}
	return t.repo.SongEnglish(ctx, songID)
}

// Translate translates the song with the engine in Settings and keeps it, then returns it. A song translated already
// is returned as kept, unless again, which translates it anew.
func (t *Translator) Translate(ctx context.Context, songID int64, again bool) (SongEnglish, error) {
	if songID <= 0 {
		return SongEnglish{}, fault.Invalid("songId", "must be positive")
	}
	kept, err := t.repo.SongEnglish(ctx, songID)
	if err != nil {
		return SongEnglish{}, err
	}
	if len(kept.Lines) > 0 && !again {
		return kept, nil
	}
	model, err := t.model(ctx)
	if err != nil {
		return SongEnglish{}, err
	}
	lines, err := t.repo.SongLines(ctx, songID)
	if err != nil {
		return SongEnglish{}, err
	}
	var texts []string
	var ids []int64
	for _, l := range lines {
		if strings.TrimSpace(l.Text) != "" {
			texts = append(texts, l.Text)
			ids = append(ids, l.ID)
		}
	}
	if len(texts) == 0 {
		return kept, nil
	}
	if len(texts) > longestSong {
		return SongEnglish{}, fault.Invalid("song", "is too long to translate")
	}
	english, err := model.Translate(ctx, texts)
	if err != nil {
		return SongEnglish{}, err
	}
	if len(english) != len(texts) {
		return SongEnglish{}, errModel
	}
	saved := make([]Saved, 0, len(english))
	for i, e := range english {
		e = English{Natural: tidy(e.Natural), Literal: tidy(e.Literal)}
		if e.Natural == "" {
			continue
		}
		if e.Literal == e.Natural {
			e.Literal = ""
		}
		saved = append(saved, Saved{LineID: ids[i], English: e})
	}
	if len(saved) == 0 {
		return SongEnglish{}, errModel
	}
	if err := t.repo.SaveEnglish(ctx, model.Name(), saved, t.now()); err != nil {
		return SongEnglish{}, err
	}
	return t.repo.SongEnglish(ctx, songID)
}

// UseLocal makes the local model translate songs. It has to be installed first.
func (t *Translator) UseLocal(ctx context.Context) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	local := t.local.Status()
	if !local.Supported {
		return errNotLocal
	}
	if !local.Installed {
		return errNotInstall
	}
	return t.repo.SaveSettings(ctx, Settings{Engine: EngineLocal}, false, t.now())
}

// UseServer makes the model server s translate songs, once it answers a line.
func (t *Translator) UseServer(ctx context.Context, in ServerSettings) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	s, keepKey, err := t.serverSettings(ctx, in)
	if err != nil {
		return err
	}
	if err := t.check(ctx, s); err != nil {
		return err
	}
	return t.repo.SaveSettings(ctx, s, keepKey, t.now())
}

// UseService makes a translation service translate songs for everyone, once it answers a line.
func (t *Translator) UseService(ctx context.Context, in ServiceSettings) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	kept, err := t.repo.Settings(ctx)
	if err != nil {
		return err
	}
	s, keepKey, err := serviceSettings(in, kept)
	if err != nil {
		return err
	}
	if err := t.check(ctx, s); err != nil {
		return err
	}
	return t.repo.SaveSettings(ctx, s, keepKey, t.now())
}

// ChooseOwn makes a translation service, with the caller's own key, translate the caller's songs, once it answers a
// line. On a server only: on the desktop and phone apps the device's choice is already its owner's.
func (t *Translator) ChooseOwn(ctx context.Context, in ServiceSettings) error {
	if !t.accounts {
		return errNoOwn
	}
	kept, err := t.repo.Own(ctx)
	if err != nil {
		return err
	}
	s, keepKey, err := serviceSettings(in, kept)
	if err != nil {
		return err
	}
	if err := t.check(ctx, s); err != nil {
		return err
	}
	return t.repo.SaveOwn(ctx, s, keepKey, t.now())
}

// ForgetOwn deletes the caller's own service and its key: their songs are translated with what everyone's are.
func (t *Translator) ForgetOwn(ctx context.Context) error {
	if !t.accounts {
		return errNoOwn
	}
	return t.repo.ForgetOwn(ctx)
}

// ServiceModels lists a service's models, for choosing one in Settings.
func (t *Translator) ServiceModels(ctx context.Context, q ModelsQuery) ([]string, error) {
	svc, ok := serviceByID(q.Service)
	if !ok {
		return nil, errService
	}
	if !svc.Models {
		return []string{}, nil
	}
	var kept Settings
	var err error
	if q.Own {
		if !t.accounts {
			return nil, errNoOwn
		}
		kept, err = t.repo.Own(ctx)
	} else {
		if err := t.canManage(ctx); err != nil {
			return nil, err
		}
		kept, err = t.repo.Settings(ctx)
	}
	if err != nil {
		return nil, err
	}
	key, err := serviceKey(svc, q.Key, kept)
	if err != nil {
		return nil, err
	}
	models, err := t.remote.Models(ctx, Settings{Engine: EngineService, Service: svc.ID, Key: key})
	if err != nil {
		return nil, err
	}
	slices.Sort(models)
	models = slices.Compact(models)
	if len(models) > maxModels {
		models = models[:maxModels]
	}
	return models, nil
}

// check asks the model to translate a line, so settings that don't work are never kept.
func (t *Translator) check(ctx context.Context, s Settings) error {
	english, err := t.remote.Model(s).Translate(ctx, []string{checkLine})
	if err != nil {
		return err
	}
	if len(english) != 1 || tidy(english[0].Natural) == "" {
		return errModel
	}
	return nil
}

// TurnOff stops translating songs. Songs translated already keep their English.
func (t *Translator) TurnOff(ctx context.Context) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	return t.repo.SaveSettings(ctx, Settings{Engine: EngineOff}, false, t.now())
}

// InstallLocal downloads the local model in the background. Status follows it.
func (t *Translator) InstallLocal(ctx context.Context) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	if !t.local.Status().Supported {
		return errNotLocal
	}
	return t.local.Install(ctx)
}

// RemoveLocal deletes the local model, and stops translating with it.
func (t *Translator) RemoveLocal(ctx context.Context) error {
	if err := t.canManage(ctx); err != nil {
		return err
	}
	s, err := t.repo.Settings(ctx)
	if err != nil {
		return err
	}
	if s.Engine == EngineLocal {
		if err := t.repo.SaveSettings(ctx, Settings{Engine: EngineOff}, false, t.now()); err != nil {
			return err
		}
	}
	return t.local.Remove(ctx)
}

func (t *Translator) model(ctx context.Context) (Model, error) {
	if t.accounts {
		own, err := t.repo.Own(ctx)
		if err != nil {
			return nil, err
		}
		if own.Engine == EngineService && !own.Key.IsZero() {
			return t.remote.Model(own), nil
		}
	}
	s, err := t.repo.Settings(ctx)
	if err != nil {
		return nil, err
	}
	switch s.Engine {
	case EngineLocal:
		local := t.local.Status()
		if !local.Supported || !local.Installed {
			return nil, errNotInstall
		}
		return t.local, nil
	case EngineServer, EngineService:
		return t.remote.Model(s), nil
	}
	return nil, errOff
}

// serverSettings checks a model server's settings as entered, and fills in the key kept before when none is.
func (t *Translator) serverSettings(ctx context.Context, in ServerSettings) (Settings, bool, error) {
	raw := strings.TrimRight(strings.TrimSpace(in.URL), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Settings{}, false, fault.Invalid("url", "must be the server's address, starting with http:// or https://")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Settings{}, false, fault.Invalid("url", "must be only the server's address, with no name, password, or query")
	}
	if len(raw) > 500 {
		return Settings{}, false, fault.Invalid("url", "is too long")
	}
	model := strings.TrimSpace(in.Model)
	if model == "" || len(model) > 100 {
		return Settings{}, false, fault.Invalid("model", "must be the model's name on the server, up to 100 characters")
	}
	if in.Mode != ModeSong && in.Mode != ModeLine {
		return Settings{}, false, fault.Invalid("mode", "must be song or line")
	}
	s := Settings{Engine: EngineServer, URL: raw, Model: model, Mode: in.Mode}
	key := strings.TrimSpace(in.Key)
	switch {
	case in.ClearKey:
		return s, false, nil
	case key != "":
		if len(key) > 500 || strings.ContainsAny(key, " \t\r\n") {
			return Settings{}, false, fault.Invalid("key", "must be the server's API key, with no spaces")
		}
		s.Key = redact.New(key)
		return s, false, nil
	}
	kept, err := t.repo.Settings(ctx)
	if err != nil {
		return Settings{}, false, err
	}
	// The kept key goes only to the server it was entered for: never to a new address, nor a service's key to a server.
	if kept.Engine != EngineServer || !sameHost(kept.URL, raw) {
		return s, false, nil
	}
	s.Key = kept.Key
	return s, true, nil
}

func sameHost(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	return errA == nil && errB == nil && ua.Scheme == ub.Scheme && strings.EqualFold(ua.Host, ub.Host)
}

// serviceSettings checks a service's settings as entered, and fills in the key kept before when none is and the kept
// settings are for the same service.
func serviceSettings(in ServiceSettings, kept Settings) (Settings, bool, error) {
	svc, ok := serviceByID(in.Service)
	if !ok {
		return Settings{}, false, errService
	}
	s := Settings{Engine: EngineService, Service: svc.ID}
	if svc.Models {
		s.Model = strings.TrimSpace(in.Model)
		if s.Model == "" || len(s.Model) > 100 || strings.ContainsFunc(s.Model, unicode.IsControl) {
			return Settings{}, false, fault.Invalid("model", "must be one of the service's models, up to 100 characters")
		}
	}
	key, err := serviceKey(svc, in.Key, kept)
	if err != nil {
		return Settings{}, false, err
	}
	s.Key = key
	return s, strings.TrimSpace(in.Key) == "", nil
}

// serviceKey is the key entered, checked, or else the one kept for the same service.
func serviceKey(svc ServiceInfo, entered string, kept Settings) (redact.Secret, error) {
	key := strings.TrimSpace(entered)
	if key == "" {
		if kept.Engine == EngineService && kept.Service == svc.ID && !kept.Key.IsZero() {
			return kept.Key, nil
		}
		return redact.Secret{}, fault.Invalid("key", "is needed: paste your key for "+svc.Name)
	}
	if len(key) > 500 || strings.ContainsFunc(key, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return redact.Secret{}, fault.Invalid("key", "must be your key for "+svc.Name+", with no spaces")
	}
	return redact.New(key), nil
}

// canManage is nil for whoever can change translation: anyone on the desktop and phone apps, an admin on a server.
func (t *Translator) canManage(ctx context.Context) error {
	if !t.accounts {
		return nil
	}
	_, err := identity.Admin(ctx)
	return err
}

// tidy cleans a model's translation of a line: models trained on subtitles start a line with a speaker's dash or in
// lowercase, and some wrap it in quotes.
func tidy(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "- ")
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"') {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	r := []rune(s)
	if len(r) > 1000 {
		r = r[:1000]
	}
	// Subtitles often start mid-sentence in lowercase; a line of a song reads as its own sentence.
	if len(r) > 0 && r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
	}
	return string(r)
}
