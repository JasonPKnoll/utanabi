package songs

import (
	"context"
	"strconv"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/links"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// The songs list's sorts: when each was added to the library, newest first; by title, A to Z; by artist, A to Z,
// each artist's songs by title, and songs with no artist last; or when each was last played, the latest first, and
// songs never played after, newest first; or by length, shortest first, and songs whose length isn't known last. A
// playlist's songs also sort in the playlist's own order.
const (
	SortAdded    = "added"
	SortTitle    = "title"
	SortArtist   = "artist"
	SortPlayed   = "played"
	SortLength   = "length"
	SortPlaylist = "playlist"
)

// The progress filter's choices: the songs you're studying, and the ones you haven't started. You're studying a song
// once you've answered a card for one of its words (a word's card is shared by every song it's in, so practising a
// word in one song counts for the others too) or one of its lines, or practised a line you pinned from it.
const (
	ProgressStudying   = "studying"
	ProgressNotStarted = "not-started"
)

// Filters narrow the songs list. Each left empty doesn't narrow it.
type Filters struct {
	// Favourites keeps only the songs you've marked as a favourite.
	Favourites bool `json:"favourites"`
	// Played keeps only the songs you've played or opened.
	Played bool `json:"played"`
	// Progress is ProgressStudying, ProgressNotStarted, or empty for either.
	Progress string `json:"progress"`
	// Synced keeps only songs whose lyrics have line times.
	Synced bool `json:"synced"`
	// Artist keeps only songs by this artist, as the list shows it, in any ASCII case.
	Artist string `json:"artist"`
	// AddedFrom and AddedTo keep only songs added from AddedFrom up to, not including, AddedTo, in milliseconds since
	// 1970; 0 leaves that end open.
	AddedFrom int64 `json:"addedFrom"`
	AddedTo   int64 `json:"addedTo"`
	// Playlist keeps only the songs in this playlist of yours, and allows the sort SortPlaylist; 0 for any.
	Playlist int64 `json:"playlist"`
}

// SongQuery is a validated request for a page of the songs list: the page, its filters, and, when the search is a
// link, the Spotify track or YouTube video it's to, which the list finds in place of title and artist.
type SongQuery struct {
	page.Query
	Filters      Filters
	SpotifyTrack string
	YouTubeVideo string
}

// songList is what the songs list allows: search by title, artist, or link, six sorts, and pages of up to 100.
var songList = page.Spec{
	Name: "songs", Sorts: []string{SortAdded, SortTitle, SortArtist, SortPlayed, SortLength, SortPlaylist},
	DefaultLimit: 50, MaxLimit: 100,
}

// ListSongPage returns one page of the library, searched, filtered, sorted, and counted on the server.
func ListSongPage(ctx context.Context, repo Repository, req page.Request, filters Filters) (page.Page[Summary], error) {
	f, err := cleanFilters(filters)
	if err != nil {
		return page.Page[Summary]{}, err
	}
	q, err := songList.Parse(req, f.scope())
	if err != nil {
		return page.Page[Summary]{}, err
	}
	if q.Sort == SortPlaylist && f.Playlist == 0 {
		return page.Page[Summary]{}, fault.Invalid("sort", "is a playlist's order, for a playlist's songs only")
	}
	sq := SongQuery{Query: q, Filters: f}
	if id, ok := links.SpotifyTrack(q.Text); ok {
		sq.SpotifyTrack = id
	} else if id, ok := links.YouTubeVideo(q.Text); ok {
		sq.YouTubeVideo = id
	}
	return repo.SongPage(ctx, sq)
}

func cleanFilters(f Filters) (Filters, error) {
	switch f.Progress {
	case "", ProgressStudying, ProgressNotStarted:
	default:
		return Filters{}, fault.Invalid("progress", "must be "+ProgressStudying+", "+ProgressNotStarted+", or empty")
	}
	artist, err := oneLine("artist", f.Artist, maxArtistLen)
	if err != nil {
		return Filters{}, err
	}
	f.Artist = artist
	switch {
	case f.AddedFrom < 0:
		return Filters{}, fault.Invalid("addedFrom", "must not be negative")
	case f.AddedTo < 0:
		return Filters{}, fault.Invalid("addedTo", "must not be negative")
	case f.AddedTo != 0 && f.AddedFrom >= f.AddedTo:
		return Filters{}, fault.Invalid("addedTo", "must be after addedFrom")
	case f.Playlist < 0:
		return Filters{}, fault.Invalid("playlist", "must not be negative")
	}
	return f, nil
}

// scope is the filters written out, which a cursor is bound to, so one from another filter isn't used with these.
func (f Filters) scope() string {
	return strings.Join([]string{
		strconv.FormatBool(f.Favourites), strconv.FormatBool(f.Played), f.Progress, strconv.FormatBool(f.Synced), f.Artist,
		strconv.FormatInt(f.AddedFrom, 10), strconv.FormatInt(f.AddedTo, 10), strconv.FormatInt(f.Playlist, 10),
	}, "\x1f")
}
