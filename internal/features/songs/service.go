package songs

import (
	"context"
	"slices"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

// Service is the bound Wails service for songs. Every exported method here is callable by the frontend.
type Service struct {
	repo     Repository
	analyzer Analyzer
	dict     Dictionary
	timings  []TimingSource
	sources  []LyricsSource
}

// NewService returns the songs service. It analyses lines with analyzer, explains their words with dict, looks word
// times up in timings, and searches the given lyrics sources in order.
func NewService(
	repo Repository, analyzer Analyzer, dict Dictionary, timings []TimingSource, sources ...LyricsSource,
) *Service {
	return &Service{repo: repo, analyzer: analyzer, dict: dict, timings: timings, sources: sources}
}

// List returns every song, newest first. It stays for today's Library screen, which loads the whole library, until
// the Library redesign (R2.4) moves to ListPage; then it goes.
func (s *Service) List(ctx context.Context) ([]Summary, error) {
	list, err := ListSongs(ctx, s.repo)
	return list, app.Fail(ctx, err)
}

// ListPage returns one page of the library: req's search by title or artist (kana and romaji find kana titles in
// either script) or by a pasted Spotify or YouTube link, narrowed by filters, in its sort, "added" (newest first, the
// default), "title", "artist", "played" (the latest first), or "length" (shortest first), after its cursor, with the
// library's total and how many match.
func (s *Service) ListPage(ctx context.Context, req page.Request, filters Filters) (page.Page[Summary], error) {
	p, err := ListSongPage(ctx, s.repo, req, filters)
	return p, app.Fail(ctx, err)
}

// Get returns one song with its lines: their furigana, romaji, words, and word-by-word gloss.
func (s *Service) Get(ctx context.Context, id int64) (Song, error) {
	song, err := GetSong(ctx, s.repo, s.analyzer, s.dict, id)
	return song, app.Fail(ctx, err)
}

// SetFavourite marks the song as one of your favourites, or unmarks it.
func (s *Service) SetFavourite(ctx context.Context, id int64, favourite bool) error {
	return app.Fail(ctx, SetFavourite(ctx, s.repo, id, favourite))
}

// Played saves that you're playing or reading the song, at the line in position line, for Recently played and
// Continue. The song view calls it as you open a song and, now and then, as the line moves.
func (s *Service) Played(ctx context.Context, id int64, line int) error {
	return app.Fail(ctx, SetPlayed(ctx, s.repo, id, line, time.Now()))
}

// Continue returns the song you played last and the line you were on, or null when you've played none.
func (s *Service) Continue(ctx context.Context) (*Continue, error) {
	c, err := s.repo.LastPlayed(ctx)
	return c, app.Fail(ctx, err)
}

// Add saves a song with lyrics the user typed in.
func (s *Service) Add(ctx context.Context, song NewSong) (Song, error) {
	saved, err := AddSong(ctx, s.repo, s.analyzer, s.dict, song)
	return saved, app.Fail(ctx, err)
}

// LookupWord returns every meaning of a word, for the word sheet. entryID is the entry the word in the song points
// at, or 0.
func (s *Service) LookupWord(ctx context.Context, lemma, reading string, entryID int64) (Meanings, error) {
	meanings, err := LookupWord(ctx, s.dict, lemma, reading, entryID)
	return meanings, app.Fail(ctx, err)
}

// LookupEntries returns the meanings of the dictionary entries with the given IDs in one call, so a song's words can
// open their sheets without asking again.
func (s *Service) LookupEntries(ctx context.Context, ids []int64) ([]Meanings, error) {
	meanings, err := LookupEntries(ctx, s.dict, ids)
	return meanings, app.Fail(ctx, err)
}

// SearchSources returns the names of the online lyrics sources that are on, in the order search asks them. Empty
// means online search is turned off.
func (s *Service) SearchSources() []string {
	names := make([]string, len(s.sources))
	for i, src := range s.sources {
		names[i] = src.Name()
	}
	return names
}

// Search finds songs with lyrics at the online lyrics sources.
func (s *Service) Search(ctx context.Context, query string) (SearchResult, error) {
	result, err := SearchSongs(ctx, s.repo, s.sources, query)
	for _, failure := range result.failures {
		app.Note(ctx, failure)
	}
	return result, app.Fail(ctx, err)
}

// AddFromSource saves a song found by Search to the library, or returns it if it's already there. When its lyrics
// are synced, it looks its word times up too; a song the timing sources don't have, or can't be reached for, is
// saved all the same.
func (s *Service) AddFromSource(ctx context.Context, source, ref string) (Song, error) {
	song, err := AddFromSource(ctx, s.repo, s.analyzer, s.dict, s.sources, source, ref)
	if err != nil {
		return song, app.Fail(ctx, err)
	}
	if len(s.timings) > 0 && slices.ContainsFunc(song.Lines, func(l Line) bool { return l.StartMS != nil }) &&
		!slices.ContainsFunc(song.Lines, func(l Line) bool { return len(l.Times) > 0 }) {
		if _, err := FindWordTimes(ctx, s.repo, s.analyzer, s.timings, song.ID); err != nil {
			app.Note(ctx, err)
		}
	}
	return song, nil
}

// TimingSources returns the names of the word timing databases that are on, in the order they're asked. Empty means
// word times are only ever yours.
func (s *Service) TimingSources() []string {
	names := make([]string, len(s.timings))
	for i, src := range s.timings {
		names[i] = src.Name()
	}
	return names
}

// FindWordTimes looks the song's word times up in the timing databases and saves them, for the lines you haven't
// timed yourself. It says how many lines got times, and from where; none when no database has the song.
func (s *Service) FindWordTimes(ctx context.Context, songID int64) (FoundTimes, error) {
	found, err := FindWordTimes(ctx, s.repo, s.analyzer, s.timings, songID)
	return found, app.Fail(ctx, err)
}

// SetLineTimes saves when the words of one line start, as you tapped them along with the song, or removes the
// line's word times when there are none. It returns the times as saved.
func (s *Service) SetLineTimes(ctx context.Context, change LineTimesChange) ([]WordTime, error) {
	times, err := SetLineTimes(ctx, s.repo, change)
	return times, app.Fail(ctx, err)
}

// ClearWordTimes removes every word time of a song, yours and found ones.
func (s *Service) ClearWordTimes(ctx context.Context, songID int64) error {
	return app.Fail(ctx, ClearWordTimes(ctx, s.repo, songID))
}

// SetSungReading sets how a word of a song is sung when that isn't how it's written, such as 羅針盤 sung コンパス, or
// removes it when the reading is empty. It returns the song as it shows now.
func (s *Service) SetSungReading(ctx context.Context, change SungReadingChange) (Song, error) {
	song, err := SetSungReading(ctx, s.repo, s.analyzer, s.dict, change)
	return song, app.Fail(ctx, err)
}

// Delete deletes songs from your library at once; Restore brings them back, for the toast's Undo. Up to 500 at a
// time, all or none.
func (s *Service) Delete(ctx context.Context, ids []int64) error {
	return app.Fail(ctx, DeleteSongs(ctx, s.repo, ids, time.Now()))
}

// Restore brings back songs you deleted a moment ago, with your progress, favourite, playlists, and the rest as they
// were.
func (s *Service) Restore(ctx context.Context, ids []int64) error {
	return app.Fail(ctx, RestoreSongs(ctx, s.repo, ids))
}

// Tools is the bound Wails service for the admins' song tools, for testing, on only with UTANABI_SONG_TOOLS on a
// server. Every method checks the signed-in user is an admin.
type Tools struct {
	kit Toolkit
	on  bool
}

// NewTools returns the song tools, working with kit, and on only when on is true.
func NewTools(kit Toolkit, on bool) *Tools {
	return &Tools{kit: kit, on: on}
}

// Available says whether the song tools are on and the signed-in user is an admin, so the app can offer them.
func (t *Tools) Available(ctx context.Context) bool {
	_, err := identity.Admin(ctx)
	return t.on && err == nil
}

// TimedSongs lists the songs the word timing databases have whose title or artist has query in it.
func (t *Tools) TimedSongs(ctx context.Context, query string) ([]TimedSong, error) {
	if !t.on {
		return nil, app.Fail(ctx, fault.ErrNotFound)
	}
	songs, err := t.kit.TimedSongs(ctx, query)
	return songs, app.Fail(ctx, err)
}

// AddTimedSong adds a song a word timing database has, with LRCLIB's lyrics that its word times fit, and those times.
func (t *Tools) AddTimedSong(ctx context.Context, sheet string) (ToolResult, error) {
	if !t.on {
		return ToolResult{}, app.Fail(ctx, fault.ErrNotFound)
	}
	result, err := t.kit.AddTimedSong(ctx, sheet)
	return result, app.Fail(ctx, err)
}

// ReaddSong builds one of your songs again as if just added: lyrics fetched again, analysed fresh, and word times
// looked up again. It keeps the song's offsets and matched track and video.
func (t *Tools) ReaddSong(ctx context.Context, songID int64) (ToolResult, error) {
	if !t.on {
		return ToolResult{}, app.Fail(ctx, fault.ErrNotFound)
	}
	result, err := t.kit.ReaddSong(ctx, songID)
	return result, app.Fail(ctx, err)
}

// Playlists is the bound Wails service for your playlists: songs of your library in an order you choose. Every
// exported method here is callable by the frontend.
type Playlists struct {
	repo PlaylistRepository
}

// NewPlaylists returns the playlists service.
func NewPlaylists(repo PlaylistRepository) *Playlists {
	return &Playlists{repo: repo}
}

// List returns one page of your playlists: req's search by name, in its sort, "name" (A to Z, the default),
// "updated" (the latest changed first), or "created" (the newest first), after its cursor, with how many you have
// and how many match. songID, when not 0, marks with hasSong the playlists that hold that song. A playlist's songs
// are the songs list's (Service.ListPage), with its filter playlist and, for its own order, the sort "playlist".
func (p *Playlists) List(ctx context.Context, req page.Request, songID int64) (page.Page[Playlist], error) {
	list, err := ListPlaylists(ctx, p.repo, req, songID)
	return list, app.Fail(ctx, err)
}

// Get returns one of your playlists.
func (p *Playlists) Get(ctx context.Context, id int64) (Playlist, error) {
	pl, err := GetPlaylist(ctx, p.repo, id)
	return pl, app.Fail(ctx, err)
}

// Create makes a playlist, with songs of your library to start it with, in order, if any.
func (p *Playlists) Create(ctx context.Context, in NewPlaylist) (Playlist, error) {
	pl, err := CreatePlaylist(ctx, p.repo, in, time.Now())
	return pl, app.Fail(ctx, err)
}

// Rename gives one of your playlists a new name.
func (p *Playlists) Rename(ctx context.Context, id int64, name string) (Playlist, error) {
	pl, err := RenamePlaylist(ctx, p.repo, id, name, time.Now())
	return pl, app.Fail(ctx, err)
}

// Delete deletes one of your playlists at once; Restore brings it back, for its toast's Undo.
func (p *Playlists) Delete(ctx context.Context, id int64) error {
	return app.Fail(ctx, DeletePlaylist(ctx, p.repo, id, time.Now()))
}

// Restore brings back a playlist you deleted a moment ago, with its songs as they were.
func (p *Playlists) Restore(ctx context.Context, id int64) (Playlist, error) {
	pl, err := RestorePlaylist(ctx, p.repo, id)
	return pl, app.Fail(ctx, err)
}

// Add puts songs of your library into a playlist, just before the song change.before or at the end when it's 0. A
// song already in it stays where it is. It returns the songs it added, in order, for its toast's Undo.
func (p *Playlists) Add(ctx context.Context, change PlaylistChange) ([]int64, error) {
	added, err := AddToPlaylist(ctx, p.repo, change, time.Now())
	return added, app.Fail(ctx, err)
}

// Move moves songs within a playlist to just before the song change.before, or to the end when it's 0, in the order
// given.
func (p *Playlists) Move(ctx context.Context, change PlaylistChange) error {
	return app.Fail(ctx, MoveInPlaylist(ctx, p.repo, change, time.Now()))
}

// Remove takes songs out of a playlist (they stay in your library), and says how many were in it.
func (p *Playlists) Remove(ctx context.Context, playlistID int64, songIDs []int64) (int, error) {
	n, err := RemoveFromPlaylist(ctx, p.repo, playlistID, songIDs, time.Now())
	return n, app.Fail(ctx, err)
}
