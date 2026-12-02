// Package recents keeps what each owner searched for and opened lately, so search can offer it again: the desktop's
// search palette and the phone's search screen show recent searches and recent songs before anything is typed.
package recents

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Keep is how many recent searches, and how many recent songs, each owner keeps. Adding one past it lets the oldest
// go.
const Keep = 20

// Search is a search you ran, and when you last ran it, in milliseconds.
type Search struct {
	Query  string `json:"query"`
	UsedAt int64  `json:"usedAt"`
}

// Song is a song in your library you opened lately, and when, in milliseconds.
type Song struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	OpenedAt int64  `json:"openedAt"`
}

// Repository keeps the caller's recent searches and songs.
type Repository interface {
	// Searches returns the newest keep searches, newest first.
	Searches(ctx context.Context, keep int) ([]Search, error)
	// SaveSearch adds query, or moves it to the top when it's there already, and lets all but the newest keep go.
	SaveSearch(ctx context.Context, query string, at time.Time, keep int) error
	// ClearSearches removes every recent search.
	ClearSearches(ctx context.Context) error
	// Songs returns the newest keep songs opened, newest first.
	Songs(ctx context.Context, keep int) ([]Song, error)
	// SaveSong adds the song, or moves it to the top, and lets all but the newest keep go. It returns
	// fault.ErrNotFound when the song isn't in the caller's library.
	SaveSong(ctx context.Context, songID int64, at time.Time, keep int) error
}

// ListSearches returns your recent searches, newest first.
func ListSearches(ctx context.Context, repo Repository) ([]Search, error) {
	return repo.Searches(ctx, Keep)
}

// AddSearch keeps query as a recent search, normalized as a list's search is, with its spaces collapsed, so the same
// search is kept once.
func AddSearch(ctx context.Context, repo Repository, query string, at time.Time) error {
	q, err := cleanQuery(query)
	if err != nil {
		return err
	}
	return repo.SaveSearch(ctx, q, at, Keep)
}

// ClearSearches forgets every recent search.
func ClearSearches(ctx context.Context, repo Repository) error {
	return repo.ClearSearches(ctx)
}

// ListSongs returns the songs you opened lately, newest first.
func ListSongs(ctx context.Context, repo Repository) ([]Song, error) {
	return repo.Songs(ctx, Keep)
}

// AddSong keeps a song of your library as opened at at.
func AddSong(ctx context.Context, repo Repository, songID int64, at time.Time) error {
	if songID <= 0 {
		return fault.Invalid("songId", "must be positive")
	}
	return repo.SaveSong(ctx, songID, at, Keep)
}

var errQueryTooLong = fault.Invalid("query", "must be at most "+strconv.Itoa(page.MaxQueryLen)+" characters")

func cleanQuery(s string) (string, error) {
	// A guard before the work of normalizing: no search this long is real, however many spaces it has.
	if len(s) > 16*page.MaxQueryLen {
		return "", errQueryTooLong
	}
	s = strings.Join(strings.Fields(jtext.Normalize(s)), " ")
	switch {
	case s == "":
		return "", fault.Invalid("query", "is required")
	case utf8.RuneCountInString(s) > page.MaxQueryLen:
		return "", errQueryTooLong
	}
	return s, nil
}
