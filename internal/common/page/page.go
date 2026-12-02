// Package page is the shared shape of a list that can grow: a request with search text, a sort from an allow-list, a
// limit, and an opaque cursor, and a response with one page of items, the list's total, how many match, and the
// cursor for the next page. Paging is by keyset (where the last row left off), never by offset; see
// docs/decisions/0017-cursor-paging-for-long-lists.md. It holds no SQL: each slice writes its own query in its
// sqlite.go, with Pattern and Terms for the search and Query.After and Query.Next for the cursor.
package page

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// MaxQueryLen is the longest search text, in characters.
const MaxQueryLen = 200

// Request is what the frontend asks of a list. Every field may be left empty: no search, the list's default sort,
// its default limit, and the first page.
type Request struct {
	// Query is the search text.
	Query string `json:"query"`
	// Sort is one of the list's sorts, or empty for its default.
	Sort string `json:"sort"`
	// Limit is how many items a page holds, or 0 for the list's default.
	Limit int `json:"limit"`
	// Cursor is the Next of the page before, or empty for the first page.
	Cursor string `json:"cursor"`
}

// Page is one page of a list.
type Page[T any] struct {
	Items []T `json:"items"`
	// Total is how many items the whole list holds, whatever the search and filters.
	Total int `json:"total"`
	// Matched is how many items the search and filters match: Total when there are none.
	Matched int `json:"matched"`
	// Next is the cursor for the page after this one, or empty when this is the last.
	Next string `json:"next"`
}

// Spec is what a list allows: its name, which a cursor is bound to, its sorts, and its limits.
type Spec struct {
	// Name tells one list's cursors from another's, such as "songs".
	Name string
	// Sorts is the allow-list of sort keys. The first is the default.
	Sorts []string
	// DefaultLimit is a page's size when the request asks for none; MaxLimit the most it may ask for.
	DefaultLimit int
	MaxLimit     int
}

// Query is a validated Request, for a repository to run.
type Query struct {
	// Text is the search text, normalized and with its spaces collapsed, or empty for no search.
	Text string
	Sort string
	// Limit is how many items to return. A repository asks for one more, to know whether there's a next page.
	Limit int
	// After is where the page before left off, or nil for the first page.
	After *Position

	list  string
	scope string
}

// Parse validates a request against the list's spec. scope is what else the results depend on, such as the list's
// filters written out, so a cursor from one filter can't be used with another; most lists pass none. Bad input is
// fault.Invalid, naming the field.
func (s Spec) Parse(r Request, scope ...string) (Query, error) {
	q := Query{list: s.Name, scope: strings.Join(scope, "\x1f")}

	text, err := cleanQuery(r.Query)
	if err != nil {
		return Query{}, err
	}
	q.Text = text

	switch {
	case r.Sort == "":
		q.Sort = s.Sorts[0]
	case slices.Contains(s.Sorts, r.Sort):
		q.Sort = r.Sort
	default:
		return Query{}, fault.Invalid("sort", "must be one of "+strings.Join(s.Sorts, ", "))
	}

	switch {
	case r.Limit == 0:
		q.Limit = s.DefaultLimit
	case r.Limit < 0:
		return Query{}, fault.Invalid("limit", "must be positive")
	case r.Limit > s.MaxLimit:
		return Query{}, fault.Invalid("limit", "must be at most "+strconv.Itoa(s.MaxLimit))
	default:
		q.Limit = r.Limit
	}

	if r.Cursor != "" {
		after, err := decode(r.Cursor, q.Sort, q.scopeHash())
		if err != nil {
			return Query{}, err
		}
		q.After = &after
	}
	return q, nil
}

// Next returns the cursor for the page that starts after the row at p, the last row of this page.
func (q Query) Next(p Position) string {
	return encode(q.Sort, q.scopeHash(), p)
}

// scopeHash is a hash of what else a cursor must agree with to be used: the list, the search, and the scope.
func (q Query) scopeHash() string {
	sum := sha256.Sum256([]byte(strings.Join([]string{q.list, q.Text, q.scope}, "\x1e")))
	return hex.EncodeToString(sum[:sumLen])
}

func cleanQuery(s string) (string, error) {
	// A guard before the work of normalizing: no search this long is real, however many spaces it has.
	if len(s) > 16*MaxQueryLen {
		return "", fault.Invalid("query", "must be at most "+strconv.Itoa(MaxQueryLen)+" characters")
	}
	s = strings.Join(strings.Fields(jtext.Normalize(s)), " ")
	if utf8.RuneCountInString(s) > MaxQueryLen {
		return "", fault.Invalid("query", "must be at most "+strconv.Itoa(MaxQueryLen)+" characters")
	}
	return s, nil
}
