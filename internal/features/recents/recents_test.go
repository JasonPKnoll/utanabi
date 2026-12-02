package recents

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

var clock = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

type fakeRepo struct {
	saved    []string
	keep     int
	songs    []int64
	cleared  bool
	notFound bool
}

func (f *fakeRepo) Searches(_ context.Context, keep int) ([]Search, error) {
	f.keep = keep
	return []Search{{Query: "yoru", UsedAt: 1}}, nil
}

func (f *fakeRepo) SaveSearch(_ context.Context, query string, at time.Time, keep int) error {
	if !at.Equal(clock) {
		return errors.New("recents: wrong time")
	}
	f.saved = append(f.saved, query)
	f.keep = keep
	return nil
}

func (f *fakeRepo) ClearSearches(context.Context) error {
	f.cleared = true
	return nil
}

func (f *fakeRepo) Songs(_ context.Context, keep int) ([]Song, error) {
	f.keep = keep
	return []Song{{ID: 3, Title: "夜", OpenedAt: 1}}, nil
}

func (f *fakeRepo) SaveSong(_ context.Context, songID int64, _ time.Time, keep int) error {
	if f.notFound {
		return fault.ErrNotFound
	}
	f.songs = append(f.songs, songID)
	f.keep = keep
	return nil
}

func TestAddSearchKeepsTheQueryNormalized(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
		want  string
	}{
		{name: "as typed", query: "yoru ni kakeru", want: "yoru ni kakeru"},
		{name: "spaces collapsed and trimmed", query: "  yoru \t ni\nkakeru ", want: "yoru ni kakeru"},
		{name: "half-width katakana made full-width", query: "ﾖﾙﾆｶｹﾙ", want: "ヨルニカケル"},
		{name: "a link", query: "https://youtu.be/x8VYWazR5mE", want: "https://youtu.be/x8VYWazR5mE"},
		{name: "two hundred characters", query: strings.Repeat("夜", 200), want: strings.Repeat("夜", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{}
			if err := AddSearch(t.Context(), repo, tt.query, clock); err != nil {
				t.Fatalf("AddSearch: %v", err)
			}
			if len(repo.saved) != 1 || repo.saved[0] != tt.want {
				t.Errorf("saved %q, want %q", repo.saved, tt.want)
			}
			if repo.keep != Keep {
				t.Errorf("keep = %d, want %d", repo.keep, Keep)
			}
		})
	}
}

func TestAddSearchRefusesBadQueries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{name: "empty", query: ""},
		{name: "only spaces", query: " \t\n "},
		{name: "too long", query: strings.Repeat("夜", 201)},
		{name: "far too long to normalize", query: strings.Repeat(" ", 4000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{}
			err := AddSearch(t.Context(), repo, tt.query, clock)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != "query" {
				t.Errorf("got %v, want invalid query", err)
			}
			if len(repo.saved) != 0 {
				t.Errorf("saved %q, want nothing", repo.saved)
			}
		})
	}
}

func TestListsAskForTheNewestKept(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	if got, err := ListSearches(t.Context(), repo); err != nil || len(got) != 1 || repo.keep != Keep {
		t.Errorf("ListSearches = %v, %v, keep %d", got, err, repo.keep)
	}
	repo.keep = 0
	if got, err := ListSongs(t.Context(), repo); err != nil || len(got) != 1 || repo.keep != Keep {
		t.Errorf("ListSongs = %v, %v, keep %d", got, err, repo.keep)
	}
}

func TestClearSearches(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	if err := ClearSearches(t.Context(), repo); err != nil || !repo.cleared {
		t.Errorf("ClearSearches = %v, cleared %v", err, repo.cleared)
	}
}

func TestAddSong(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	if err := AddSong(t.Context(), repo, 7, clock); err != nil || len(repo.songs) != 1 || repo.songs[0] != 7 {
		t.Errorf("AddSong = %v, saved %v", err, repo.songs)
	}
	for _, id := range []int64{0, -1} {
		var invalid *fault.InvalidError
		if err := AddSong(t.Context(), repo, id, clock); !errors.As(err, &invalid) || invalid.Field != "songId" {
			t.Errorf("AddSong(%d) = %v, want invalid songId", id, err)
		}
	}
	gone := &fakeRepo{notFound: true}
	if err := AddSong(t.Context(), gone, 7, clock); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a song not in the library: %v, want not found", err)
	}
}
