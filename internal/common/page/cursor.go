package page

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// Position is where a page left off: the sort key of its last row, and that row's ID, which breaks ties, so rows
// with the same key are neither skipped nor repeated. A sort by text uses Text, a sort by a number or a time Number;
// a sort by more than one key uses what it needs of the three, such as artist (Text), then title (Then).
type Position struct {
	Text   string `json:"t,omitempty"`
	Then   string `json:"u,omitempty"`
	Number int64  `json:"n,omitempty"`
	ID     int64  `json:"i"`
}

// cursor is what a cursor holds: the sort in the clear, a hash of the rest of what it belongs to, and the position.
type cursor struct {
	Sort  string `json:"s"`
	Scope string `json:"f"`
	Position
}

// sumLen is how many bytes of SHA-256 end a cursor. The sum catches a cursor edited or cut short; it isn't a secret,
// and needn't be: a cursor only says where to start in the caller's own list, its values reach SQL only as
// parameters, and the query is still scoped to the owner.
const sumLen = 8

var (
	errTampered     = fault.Invalid("cursor", "is not one this list gave")
	errAnotherSort  = fault.Invalid("cursor", "belongs to another sort")
	errAnotherQuery = fault.Invalid("cursor", "belongs to another search")
)

// maxCursorLen bounds a cursor before decoding: a position's text is at most a few hundred characters.
const maxCursorLen = 4096

func encode(sort, scope string, p Position) string {
	body, err := json.Marshal(cursor{Sort: sort, Scope: scope, Position: p})
	if err != nil {
		// A struct of strings and integers always marshals.
		panic("page: cursor would not encode (" + err.Error() + ")")
	}
	sum := sha256.Sum256(body)
	return base64.RawURLEncoding.EncodeToString(append(body, sum[:sumLen]...))
}

func decode(s, sort, scope string) (Position, error) {
	if len(s) > maxCursorLen {
		return Position{}, errTampered
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) <= sumLen {
		return Position{}, errTampered
	}
	body, sum := raw[:len(raw)-sumLen], raw[len(raw)-sumLen:]
	want := sha256.Sum256(body)
	if !bytes.Equal(sum, want[:sumLen]) {
		return Position{}, errTampered
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var c cursor
	if err := dec.Decode(&c); err != nil {
		return Position{}, errTampered
	}
	switch {
	case c.Sort != sort:
		return Position{}, errAnotherSort
	case c.Scope != scope:
		return Position{}, errAnotherQuery
	}
	return c.Position, nil
}
