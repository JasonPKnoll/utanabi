package songs

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// fakePlaylists records what reached the repository, so a test can check that bad input never does.
type fakePlaylists struct {
	calls   []string
	names   []string
	changes []PlaylistChange
	queries []PlaylistQuery
	purges  []time.Time
}

func (f *fakePlaylists) PlaylistPage(_ context.Context, q PlaylistQuery) (page.Page[Playlist], error) {
	f.calls = append(f.calls, "page")
	f.queries = append(f.queries, q)
	return page.Page[Playlist]{}, nil
}

func (f *fakePlaylists) PlaylistByID(context.Context, int64) (Playlist, error) {
	f.calls = append(f.calls, "get")
	return Playlist{}, nil
}

func (f *fakePlaylists) CreatePlaylist(_ context.Context, name string, ids []int64, _ time.Time) (Playlist, error) {
	f.calls = append(f.calls, "create")
	f.names = append(f.names, name)
	f.changes = append(f.changes, PlaylistChange{SongIDs: ids})
	return Playlist{Name: name}, nil
}

func (f *fakePlaylists) RenamePlaylist(_ context.Context, _ int64, name string, _ time.Time) (Playlist, error) {
	f.calls = append(f.calls, "rename")
	f.names = append(f.names, name)
	return Playlist{Name: name}, nil
}

func (f *fakePlaylists) DeletePlaylist(_ context.Context, _ int64, _, purge time.Time) error {
	f.calls = append(f.calls, "delete")
	f.purges = append(f.purges, purge)
	return nil
}

func (f *fakePlaylists) RestorePlaylist(context.Context, int64) (Playlist, error) {
	f.calls = append(f.calls, "restore")
	return Playlist{}, nil
}

func (f *fakePlaylists) AddToPlaylist(_ context.Context, c PlaylistChange, _ time.Time) ([]int64, error) {
	f.calls = append(f.calls, "add")
	f.changes = append(f.changes, c)
	return c.SongIDs, nil
}

func (f *fakePlaylists) MoveInPlaylist(_ context.Context, c PlaylistChange, _ time.Time) error {
	f.calls = append(f.calls, "move")
	f.changes = append(f.changes, c)
	return nil
}

func (f *fakePlaylists) RemoveFromPlaylist(_ context.Context, id int64, ids []int64, _ time.Time) (int, error) {
	f.calls = append(f.calls, "remove")
	f.changes = append(f.changes, PlaylistChange{PlaylistID: id, SongIDs: ids})
	return len(ids), nil
}

func wantInvalid(t *testing.T, err error, field string) {
	t.Helper()
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != field {
		t.Errorf("err = %v, want invalid %s", err, field)
	}
}

func TestPlaylistsRefuseBadInput(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1_700_000_000_000)
	tooMany := make([]int64, maxPlaylistChange+1)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	tests := []struct {
		name  string
		call  func(repo *fakePlaylists) error
		field string
	}{
		{name: "a playlist with no name", field: "name", call: func(r *fakePlaylists) error {
			_, err := CreatePlaylist(t.Context(), r, NewPlaylist{Name: "   "}, now)
			return err
		}},
		{name: "a name on two lines", field: "name", call: func(r *fakePlaylists) error {
			_, err := CreatePlaylist(t.Context(), r, NewPlaylist{Name: "夜\n朝"}, now)
			return err
		}},
		{name: "a name too long", field: "name", call: func(r *fakePlaylists) error {
			_, err := CreatePlaylist(t.Context(), r, NewPlaylist{Name: strings.Repeat("夜", maxPlaylistNameLen+1)}, now)
			return err
		}},
		{name: "a new playlist with a song that isn't one", field: "songIds", call: func(r *fakePlaylists) error {
			_, err := CreatePlaylist(t.Context(), r, NewPlaylist{Name: "Drive", SongIDs: []int64{3, 0}}, now)
			return err
		}},
		{name: "renaming no playlist", field: "id", call: func(r *fakePlaylists) error {
			_, err := RenamePlaylist(t.Context(), r, 0, "Drive", now)
			return err
		}},
		{name: "renaming to nothing", field: "name", call: func(r *fakePlaylists) error {
			_, err := RenamePlaylist(t.Context(), r, 1, "", now)
			return err
		}},
		{name: "getting no playlist", field: "id", call: func(r *fakePlaylists) error {
			_, err := GetPlaylist(t.Context(), r, -1)
			return err
		}},
		{name: "deleting no playlist", field: "id", call: func(r *fakePlaylists) error {
			return DeletePlaylist(t.Context(), r, 0, now)
		}},
		{name: "restoring no playlist", field: "id", call: func(r *fakePlaylists) error {
			_, err := RestorePlaylist(t.Context(), r, 0)
			return err
		}},
		{name: "adding to no playlist", field: "playlistId", call: func(r *fakePlaylists) error {
			_, err := AddToPlaylist(t.Context(), r, PlaylistChange{SongIDs: []int64{1}}, now)
			return err
		}},
		{name: "adding no songs", field: "songIds", call: func(r *fakePlaylists) error {
			_, err := AddToPlaylist(t.Context(), r, PlaylistChange{PlaylistID: 1}, now)
			return err
		}},
		{name: "adding too many songs at once", field: "songIds", call: func(r *fakePlaylists) error {
			_, err := AddToPlaylist(t.Context(), r, PlaylistChange{PlaylistID: 1, SongIDs: tooMany}, now)
			return err
		}},
		{name: "adding before a song that isn't one", field: "before", call: func(r *fakePlaylists) error {
			_, err := AddToPlaylist(t.Context(), r, PlaylistChange{PlaylistID: 1, SongIDs: []int64{1}, Before: -2}, now)
			return err
		}},
		{name: "moving a song before itself", field: "before", call: func(r *fakePlaylists) error {
			return MoveInPlaylist(t.Context(), r, PlaylistChange{PlaylistID: 1, SongIDs: []int64{4, 5}, Before: 5}, now)
		}},
		{name: "moving a negative song", field: "songIds", call: func(r *fakePlaylists) error {
			return MoveInPlaylist(t.Context(), r, PlaylistChange{PlaylistID: 1, SongIDs: []int64{-4}}, now)
		}},
		{name: "removing from no playlist", field: "playlistId", call: func(r *fakePlaylists) error {
			_, err := RemoveFromPlaylist(t.Context(), r, 0, []int64{1}, now)
			return err
		}},
		{name: "removing no songs", field: "songIds", call: func(r *fakePlaylists) error {
			_, err := RemoveFromPlaylist(t.Context(), r, 1, nil, now)
			return err
		}},
		{name: "listing for a negative song", field: "songId", call: func(r *fakePlaylists) error {
			_, err := ListPlaylists(t.Context(), r, page.Request{}, -1)
			return err
		}},
		{name: "listing in an unknown sort", field: "sort", call: func(r *fakePlaylists) error {
			_, err := ListPlaylists(t.Context(), r, page.Request{Sort: "added"}, 0)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakePlaylists{}
			wantInvalid(t, tt.call(repo), tt.field)
			if len(repo.calls) != 0 {
				t.Errorf("asked the repository %v, want nothing", repo.calls)
			}
		})
	}
}

func TestCreatePlaylistCleansTheNameAndSongs(t *testing.T) {
	t.Parallel()

	repo := &fakePlaylists{}
	if _, err := CreatePlaylist(t.Context(), repo, NewPlaylist{Name: "  ﾄﾞﾗｲﾌﾞ  ", SongIDs: []int64{3, 1, 3}}, time.Now()); err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	if got, want := repo.names, []string{"ドライブ"}; !reflect.DeepEqual(got, want) {
		t.Errorf("name = %q, want %q", got, want)
	}
	if got, want := repo.changes[0].SongIDs, []int64{3, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("songs = %v, want %v, each once in the order given", got, want)
	}
}

func TestAddToPlaylistDropsSongsGivenTwice(t *testing.T) {
	t.Parallel()

	repo := &fakePlaylists{}
	added, err := AddToPlaylist(t.Context(), repo, PlaylistChange{PlaylistID: 7, SongIDs: []int64{5, 2, 5, 2, 9}, Before: 4},
		time.Now())
	if err != nil {
		t.Fatalf("AddToPlaylist: %v", err)
	}
	want := PlaylistChange{PlaylistID: 7, SongIDs: []int64{5, 2, 9}, Before: 4}
	if len(added) != 3 || !reflect.DeepEqual(repo.changes, []PlaylistChange{want}) {
		t.Errorf("added %v as %+v, want 3 as %+v", added, repo.changes, want)
	}
}

func TestDeletePlaylistLetsGoOfThoseDeletedAnHourAgo(t *testing.T) {
	t.Parallel()

	repo := &fakePlaylists{}
	now := time.UnixMilli(1_700_000_000_000)
	if err := DeletePlaylist(t.Context(), repo, 3, now); err != nil {
		t.Fatalf("DeletePlaylist: %v", err)
	}
	if want := []time.Time{now.Add(-keepDeleted)}; !reflect.DeepEqual(repo.purges, want) {
		t.Errorf("purged before %v, want %v", repo.purges, want)
	}
}

func TestListPlaylistsBindsTheCursorToTheSong(t *testing.T) {
	t.Parallel()

	repo := &fakePlaylists{}
	if _, err := ListPlaylists(t.Context(), repo, page.Request{Sort: PlaylistSortUpdated}, 4); err != nil {
		t.Fatalf("ListPlaylists: %v", err)
	}
	q := repo.queries[0]
	if q.SongID != 4 || q.Sort != PlaylistSortUpdated || q.Limit != 50 {
		t.Fatalf("query = %+v, want song 4, sort updated, limit 50", q)
	}
	cursor := q.Next(page.Position{Number: 1, ID: 1})
	_, err := ListPlaylists(t.Context(), repo, page.Request{Sort: PlaylistSortUpdated, Cursor: cursor}, 5)
	wantInvalid(t, err, "cursor")
}
