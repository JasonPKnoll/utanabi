package songs

import (
	"context"
	"strconv"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// The playlists list's sorts: by name, A to Z; by when each last changed, latest first; or by when each was made,
// newest first.
const (
	PlaylistSortName    = "name"
	PlaylistSortUpdated = "updated"
	PlaylistSortCreated = "created"
)

const (
	maxPlaylistNameLen = 100
	// maxPlaylistChange is the most songs one change adds, moves, or removes: a desktop selection, not a library.
	maxPlaylistChange = 500
)

// Playlist is one of your playlists: songs from your library, in the order you choose.
type Playlist struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Songs is how many songs it holds.
	Songs int `json:"songs"`
	// CreatedAt and UpdatedAt are when it was made and last changed (its name or its songs), in milliseconds since
	// 1970.
	CreatedAt int64 `json:"createdAt"`
	UpdatedAt int64 `json:"updatedAt"`
	// HasSong is true when it holds the song the list was asked about, for Add to playlist's ticks.
	HasSong bool `json:"hasSong"`
}

// NewPlaylist is a playlist to make, with the songs to start it with, in order, if any.
type NewPlaylist struct {
	Name    string  `json:"name"`
	SongIDs []int64 `json:"songIds"`
}

// PlaylistChange adds songs to a playlist, or moves songs already in it, to just before the song Before, or to the
// end when Before is 0, in the order given.
type PlaylistChange struct {
	PlaylistID int64   `json:"playlistId"`
	SongIDs    []int64 `json:"songIds"`
	Before     int64   `json:"before"`
}

// PlaylistQuery is a validated request for a page of the playlists list. SongID, when not 0, is a song whose
// playlists are marked with HasSong.
type PlaylistQuery struct {
	page.Query
	SongID int64
}

// PlaylistRepository stores playlists. Every playlist it reads or changes is the caller's, and every song one of
// their library; anything else is fault.ErrNotFound, as is a deleted playlist, except to RestorePlaylist.
type PlaylistRepository interface {
	// PlaylistPage returns one page of the caller's playlists, those whose name contains one of q's terms, in its
	// sort, with how many there are and how many match.
	PlaylistPage(ctx context.Context, q PlaylistQuery) (page.Page[Playlist], error)
	PlaylistByID(ctx context.Context, id int64) (Playlist, error)
	// CreatePlaylist makes a playlist at the time at, holding songIDs in order.
	CreatePlaylist(ctx context.Context, name string, songIDs []int64, at time.Time) (Playlist, error)
	RenamePlaylist(ctx context.Context, id int64, name string, at time.Time) (Playlist, error)
	// DeletePlaylist hides the playlist, deleted at the time at, so RestorePlaylist can bring it back, and lets go for
	// good the caller's playlists deleted before purge.
	DeletePlaylist(ctx context.Context, id int64, at, purge time.Time) error
	// RestorePlaylist brings back a playlist deleted and not yet let go, with its songs as they were.
	RestorePlaylist(ctx context.Context, id int64) (Playlist, error)
	// AddToPlaylist puts the songs of c not already in the playlist into it at c's place, and returns them.
	AddToPlaylist(ctx context.Context, c PlaylistChange, at time.Time) ([]int64, error)
	// MoveInPlaylist moves songs already in the playlist to c's place. Before must not be one of them.
	MoveInPlaylist(ctx context.Context, c PlaylistChange, at time.Time) error
	// RemoveFromPlaylist takes songs out of the playlist, and says how many were in it.
	RemoveFromPlaylist(ctx context.Context, id int64, songIDs []int64, at time.Time) (int, error)
}

// keepDeleted is how long something deleted stays, hidden, before it goes for good: far past the toast's Undo.
const keepDeleted = time.Hour

// playlistList is what the playlists list allows: search by name, three sorts, and pages of up to 100.
var playlistList = page.Spec{
	Name: "playlists", Sorts: []string{PlaylistSortName, PlaylistSortUpdated, PlaylistSortCreated}, DefaultLimit: 50,
	MaxLimit: 100,
}

// ListPlaylists returns one page of your playlists, searched by name and sorted on the server. songID, when not 0,
// marks the playlists that hold it.
func ListPlaylists(ctx context.Context, repo PlaylistRepository, req page.Request, songID int64) (
	page.Page[Playlist], error,
) {
	if songID < 0 {
		return page.Page[Playlist]{}, fault.Invalid("songId", "must not be negative")
	}
	q, err := playlistList.Parse(req, strconv.FormatInt(songID, 10))
	if err != nil {
		return page.Page[Playlist]{}, err
	}
	return repo.PlaylistPage(ctx, PlaylistQuery{Query: q, SongID: songID})
}

// GetPlaylist returns one of your playlists.
func GetPlaylist(ctx context.Context, repo PlaylistRepository, id int64) (Playlist, error) {
	if id <= 0 {
		return Playlist{}, fault.Invalid("id", "must be positive")
	}
	return repo.PlaylistByID(ctx, id)
}

// CreatePlaylist makes a playlist with a name, and the songs to start it with, if any.
func CreatePlaylist(ctx context.Context, repo PlaylistRepository, in NewPlaylist, now time.Time) (Playlist, error) {
	name, err := playlistName(in.Name)
	if err != nil {
		return Playlist{}, err
	}
	var ids []int64
	if len(in.SongIDs) > 0 {
		if ids, err = songIDs(in.SongIDs); err != nil {
			return Playlist{}, err
		}
	}
	return repo.CreatePlaylist(ctx, name, ids, now)
}

// RenamePlaylist gives one of your playlists a new name.
func RenamePlaylist(ctx context.Context, repo PlaylistRepository, id int64, name string, now time.Time) (
	Playlist, error,
) {
	if id <= 0 {
		return Playlist{}, fault.Invalid("id", "must be positive")
	}
	clean, err := playlistName(name)
	if err != nil {
		return Playlist{}, err
	}
	return repo.RenamePlaylist(ctx, id, clean, now)
}

// DeletePlaylist deletes one of your playlists, so that RestorePlaylist can still bring it back for a while.
func DeletePlaylist(ctx context.Context, repo PlaylistRepository, id int64, now time.Time) error {
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	return repo.DeletePlaylist(ctx, id, now, now.Add(-keepDeleted))
}

// RestorePlaylist brings back a playlist you deleted, the Undo of DeletePlaylist.
func RestorePlaylist(ctx context.Context, repo PlaylistRepository, id int64) (Playlist, error) {
	if id <= 0 {
		return Playlist{}, fault.Invalid("id", "must be positive")
	}
	return repo.RestorePlaylist(ctx, id)
}

// AddToPlaylist adds songs of your library to a playlist, before the song c.Before or at the end. A song already in
// it stays where it is. It returns the songs it added, in order, so an Undo takes out only those.
func AddToPlaylist(ctx context.Context, repo PlaylistRepository, c PlaylistChange, now time.Time) ([]int64, error) {
	clean, err := cleanChange(c)
	if err != nil {
		return nil, err
	}
	return repo.AddToPlaylist(ctx, clean, now)
}

// MoveInPlaylist moves songs within a playlist to just before the song c.Before, or to the end, keeping the order
// they're given in: dragging a selection, or Alt and an arrow key.
func MoveInPlaylist(ctx context.Context, repo PlaylistRepository, c PlaylistChange, now time.Time) error {
	clean, err := cleanChange(c)
	if err != nil {
		return err
	}
	for _, id := range clean.SongIDs {
		if id == clean.Before {
			return fault.Invalid("before", "must not be a song being moved")
		}
	}
	return repo.MoveInPlaylist(ctx, clean, now)
}

// RemoveFromPlaylist takes songs out of a playlist; they stay in your library. It says how many were in it.
func RemoveFromPlaylist(ctx context.Context, repo PlaylistRepository, id int64, ids []int64, now time.Time) (
	int, error,
) {
	if id <= 0 {
		return 0, fault.Invalid("playlistId", "must be positive")
	}
	clean, err := songIDs(ids)
	if err != nil {
		return 0, err
	}
	return repo.RemoveFromPlaylist(ctx, id, clean, now)
}

func playlistName(name string) (string, error) {
	clean, err := oneLine("name", name, maxPlaylistNameLen)
	if err != nil {
		return "", err
	}
	if clean == "" {
		return "", fault.Invalid("name", "is required")
	}
	return clean, nil
}

func cleanChange(c PlaylistChange) (PlaylistChange, error) {
	if c.PlaylistID <= 0 {
		return PlaylistChange{}, fault.Invalid("playlistId", "must be positive")
	}
	if c.Before < 0 {
		return PlaylistChange{}, fault.Invalid("before", "must not be negative")
	}
	ids, err := songIDs(c.SongIDs)
	if err != nil {
		return PlaylistChange{}, err
	}
	c.SongIDs = ids
	return c, nil
}

// songIDs checks a change's songs, and drops any given twice, keeping the first.
func songIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, fault.Invalid("songIds", "is required")
	}
	if len(ids) > maxPlaylistChange {
		return nil, fault.Invalid("songIds", "must be at most "+strconv.Itoa(maxPlaylistChange)+" songs")
	}
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, fault.Invalid("songIds", "must be positive")
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}
