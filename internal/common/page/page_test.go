package page

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

var songs = Spec{Name: "songs", Sorts: []string{"added", "title"}, DefaultLimit: 50, MaxLimit: 100}

func TestParseFillsDefaults(t *testing.T) {
	t.Parallel()

	q, err := songs.Parse(Request{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if q.Text != "" || q.Sort != "added" || q.Limit != 50 || q.After != nil {
		t.Errorf("got %+v, want no search, sort added, limit 50, first page", q)
	}
}

func TestParseCleansTheQuery(t *testing.T) {
	t.Parallel()

	q, err := songs.Parse(Request{Query: "  ﾖﾙ  ni\tkakeru \n", Sort: "title", Limit: 7})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got, want := q.Text, "ヨル ni kakeru"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if q.Sort != "title" || q.Limit != 7 {
		t.Errorf("got sort %q limit %d, want title 7", q.Sort, q.Limit)
	}
}

func TestParseRefusesBadInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		req       Request
		wantField string
	}{
		{name: "unknown sort", req: Request{Sort: "plays"}, wantField: "sort"},
		{name: "negative limit", req: Request{Limit: -1}, wantField: "limit"},
		{name: "limit over the maximum", req: Request{Limit: 101}, wantField: "limit"},
		{name: "query too long", req: Request{Query: strings.Repeat("星", MaxQueryLen+1)}, wantField: "query"},
		{name: "query far too long", req: Request{Query: strings.Repeat(" ", 20*MaxQueryLen)}, wantField: "query"},
		{name: "cursor not base64", req: Request{Cursor: "***"}, wantField: "cursor"},
		{name: "cursor too short", req: Request{Cursor: "YWJj"}, wantField: "cursor"},
		{name: "cursor far too long", req: Request{Cursor: strings.Repeat("A", maxCursorLen+1)}, wantField: "cursor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := songs.Parse(tt.req)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.wantField {
				t.Errorf("err = %v, want invalid %s", err, tt.wantField)
			}
		})
	}
}

func TestCursorRoundTrips(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  Request
		at   Position
	}{
		{name: "by number", req: Request{}, at: Position{Number: 1_700_000_000_123, ID: 42}},
		{name: "by text, searching", req: Request{Sort: "title", Query: "夜"}, at: Position{Text: "夜に駆ける", ID: 9}},
		{name: "empty key", req: Request{Sort: "title"}, at: Position{ID: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			first, err := songs.Parse(tt.req)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			next := tt.req
			next.Cursor = first.Next(tt.at)
			q, err := songs.Parse(next)
			if err != nil {
				t.Fatalf("Parse with cursor: %v", err)
			}
			if q.After == nil || !reflect.DeepEqual(*q.After, tt.at) {
				t.Errorf("After = %+v, want %+v", q.After, tt.at)
			}
		})
	}
}

func TestCursorIsRefusedOutsideItsList(t *testing.T) {
	t.Parallel()

	q, err := songs.Parse(Request{Query: "夜"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cursor := q.Next(Position{Number: 5, ID: 3})
	words := Spec{Name: "words", Sorts: []string{"added"}, DefaultLimit: 50, MaxLimit: 100}

	tests := []struct {
		name   string
		parse  func() (Query, error)
		reason string
	}{
		{name: "another sort", reason: "belongs to another sort", parse: func() (Query, error) {
			return songs.Parse(Request{Query: "夜", Sort: "title", Cursor: cursor})
		}},
		{name: "another search", reason: "belongs to another search", parse: func() (Query, error) {
			return songs.Parse(Request{Query: "星", Cursor: cursor})
		}},
		{name: "another scope", reason: "belongs to another search", parse: func() (Query, error) {
			return songs.Parse(Request{Query: "夜", Cursor: cursor}, "synced")
		}},
		{name: "another list", reason: "belongs to another search", parse: func() (Query, error) {
			return words.Parse(Request{Query: "夜", Cursor: cursor})
		}},
		{name: "a changed character", reason: "is not one this list gave", parse: func() (Query, error) {
			return songs.Parse(Request{Query: "夜", Cursor: tamper(cursor)})
		}},
		{name: "cut short", reason: "is not one this list gave", parse: func() (Query, error) {
			return songs.Parse(Request{Query: "夜", Cursor: cursor[:len(cursor)-4]})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := tt.parse()
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != "cursor" || invalid.Reason != tt.reason {
				t.Errorf("err = %v, want cursor %s", err, tt.reason)
			}
		})
	}
}

// tamper changes one character in the middle of a cursor, to another the encoding allows.
func tamper(cursor string) string {
	b := []byte(cursor)
	i := len(b) / 2
	if b[i] == 'A' {
		b[i] = 'B'
	} else {
		b[i] = 'A'
	}
	return string(b)
}
