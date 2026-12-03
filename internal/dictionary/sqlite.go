package dictionary

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// maxEntries caps one lookup. A kana form as short as に matches dozens of entries.
const maxEntries = 50

const maxFormLength = 100

// maxEntryIDs caps one Entries call: enough for every word of a long song.
const maxEntryIDs = 2000

// maxTags caps one Tags call. JMdict has fewer than 300 codes.
const maxTags = 500

// Dictionary is an open, read-only dictionary.db.
type Dictionary struct {
	db *sql.DB

	sizeMu sync.Mutex
	size   int
}

// Open opens dictionary.db read-only and checks its schema version. It returns an error that wraps ErrMissing when
// there is no file at path, and one that wraps ErrVersion when the file was built for another schema.
func Open(ctx context.Context, path string) (*Dictionary, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("dictionary: no dictionary file (%s); %w", path, ErrMissing)
	} else if err != nil {
		return nil, fmt.Errorf("dictionary: check file failed (%v)", err)
	}

	// immutable tells SQLite the file never changes while it is open, so it skips locking. An app update replaces
	// the file whole, between runs. The driver is registered by internal/store.
	q := url.Values{}
	q.Set("mode", "ro")
	q.Set("immutable", "1")
	q.Add("_pragma", "query_only(1)")
	dsn := (&url.URL{Scheme: "file", Opaque: path, RawQuery: q.Encode()}).String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("dictionary: open failed (%v)", err)
	}
	d := &Dictionary{db: db}
	if err := d.checkVersion(ctx, path); err != nil {
		return nil, errors.Join(err, d.Close())
	}
	return d, nil
}

func (d *Dictionary) checkVersion(ctx context.Context, path string) error {
	var version string
	err := d.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&version)
	if err != nil {
		return fmt.Errorf("dictionary: read schema version failed (%s); %w", path, store.Translate(err))
	}
	if version != strconv.Itoa(SchemaVersion) {
		return fmt.Errorf("dictionary: file has schema version %s and the app reads %d (%s); %w",
			version, SchemaVersion, path, ErrVersion)
	}
	return nil
}

// Close closes the database.
func (d *Dictionary) Close() error {
	if err := d.db.Close(); err != nil {
		return fmt.Errorf("dictionary: close failed (%v)", err)
	}
	return nil
}

// Lookup returns the entries with a spelling that matches form, and, when reading is not empty, that reading. The
// reading may be in hiragana or katakana. A form written only in kana also matches the same word in the other kana
// (ホラ finds ほら, おサラバ finds おさらば), since lyrics often write a word in katakana for effect. Entries spelled
// exactly as asked come first, then those whose matching spelling is common, and each comes with all its forms and
// senses, in JMdict order.
func (d *Dictionary) Lookup(ctx context.Context, form, reading string) ([]Entry, error) {
	form = jtext.Normalize(strings.TrimSpace(form))
	reading = jtext.ToHiragana(jtext.Normalize(strings.TrimSpace(reading)))
	if form == "" {
		return nil, fault.Invalid("form", "is empty")
	}
	if utf8.RuneCountInString(form) > maxFormLength || utf8.RuneCountInString(reading) > maxFormLength {
		return nil, fault.Invalid("form", fmt.Sprintf("is longer than %d characters", maxFormLength))
	}

	kana := ""
	if jtext.IsKana(form) {
		kana = jtext.ToHiragana(form)
	}
	ids, err := d.matchingEntries(ctx, form, kana, reading)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	idList, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("dictionary: encode entry IDs failed (%v)", err)
	}

	entries := make([]Entry, len(ids))
	byID := make(map[int64]*Entry, len(ids))
	for i, id := range ids {
		entries[i].ID = id
		byID[id] = &entries[i]
	}
	if err := d.addForms(ctx, string(idList), byID); err != nil {
		return nil, err
	}
	if err := d.addSenses(ctx, string(idList), byID); err != nil {
		return nil, err
	}
	return entries, nil
}

// Entries returns the entries with the given IDs, each with all its forms and senses, in the order of ids. IDs the
// dictionary doesn't have are left out, so a word saved against an older dictionary still reads.
func (d *Dictionary) Entries(ctx context.Context, ids []int64) ([]Entry, error) {
	if len(ids) > maxEntryIDs {
		return nil, fault.Invalid("ids", fmt.Sprintf("has more than %d entries", maxEntryIDs))
	}
	idList, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("dictionary: encode entry IDs failed (%v)", err)
	}
	found, err := d.knownEntries(ctx, string(idList))
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(found))
	for _, id := range ids {
		if found[id] {
			entries = append(entries, Entry{ID: id})
			found[id] = false
		}
	}
	byID := make(map[int64]*Entry, len(entries))
	for i := range entries {
		byID[entries[i].ID] = &entries[i]
	}
	if err := d.addForms(ctx, string(idList), byID); err != nil {
		return nil, err
	}
	if err := d.addSenses(ctx, string(idList), byID); err != nil {
		return nil, err
	}
	return entries, nil
}

// Spellings returns what JMdict says of each kanji spelling with each of its readings.
func (d *Dictionary) Spellings(ctx context.Context) ([]Spelling, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT f.form, f.reading, max(f.common),
		       min(EXISTS (SELECT 1 FROM senses s, json_each(s.misc) m
		                   WHERE s.entry_id = f.entry_id AND s.sense_index = 0 AND m.value = 'uk')),
		       min(f.position > (SELECT min(g.position) FROM entry_forms g
		                         WHERE g.entry_id = f.entry_id AND g.is_kanji = 1 AND g.reading = f.reading))
		FROM entry_forms f
		WHERE f.is_kanji = 1
		GROUP BY f.form, f.reading`)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	var spellings []Spelling
	for rows.Next() {
		var s Spelling
		if err := rows.Scan(&s.Form, &s.Reading, &s.Common, &s.UsuallyKana, &s.Variant); err != nil {
			return nil, store.Translate(err)
		}
		spellings = append(spellings, s)
	}
	return spellings, store.Translate(rows.Err())
}

func (d *Dictionary) knownEntries(ctx context.Context, idList string) (map[int64]bool, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT id FROM entries WHERE id IN (SELECT value FROM json_each(?))`, idList)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	found := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, store.Translate(err)
		}
		found[id] = true
	}
	return found, store.Translate(rows.Err())
}

// Tags returns the description of each of codes that the dictionary knows, such as "Godan verb with 'su' ending"
// for v5s. Codes it doesn't know are left out.
func (d *Dictionary) Tags(ctx context.Context, codes []string) (map[string]string, error) {
	if len(codes) > maxTags {
		return nil, fault.Invalid("codes", fmt.Sprintf("has more than %d codes", maxTags))
	}
	codeList, err := json.Marshal(codes)
	if err != nil {
		return nil, fmt.Errorf("dictionary: encode tag codes failed (%v)", err)
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT code, description FROM tags WHERE code IN (SELECT value FROM json_each(?))`, string(codeList))
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	tags := make(map[string]string, len(codes))
	for rows.Next() {
		var code, description string
		if err := rows.Scan(&code, &description); err != nil {
			return nil, store.Translate(err)
		}
		tags[code] = description
	}
	return tags, store.Translate(rows.Err())
}

// matchingEntries finds the entries spelled form, or, when kana is set, with a kana spelling read kana. Every reading
// is stored in hiragana, so the kana match covers either script.
func (d *Dictionary) matchingEntries(ctx context.Context, form, kana, reading string) ([]int64, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT f.entry_id
		FROM entry_forms AS f
		WHERE (f.form = ?1 OR (?2 <> '' AND f.is_kanji = 0 AND f.reading = ?2)) AND (?3 = '' OR f.reading = ?3)
		GROUP BY f.entry_id
		ORDER BY max(f.form = ?1) DESC,
			max(f.common) DESC,
			(SELECT max(a.common) FROM entry_forms AS a WHERE a.entry_id = f.entry_id) DESC,
			f.entry_id
		LIMIT ?4`, form, kana, reading, maxEntries)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, store.Translate(err)
		}
		ids = append(ids, id)
	}
	return ids, store.Translate(rows.Err())
}

func (d *Dictionary) addForms(ctx context.Context, idList string, byID map[int64]*Entry) error {
	rows, err := d.db.QueryContext(ctx, `
		SELECT entry_id, form, reading, is_kanji, common, tags
		FROM entry_forms
		WHERE entry_id IN (SELECT value FROM json_each(?))
		ORDER BY entry_id, position`, idList)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id   int64
			f    Form
			tags string
		)
		if err := rows.Scan(&id, &f.Text, &f.Reading, &f.Kanji, &f.Common, &tags); err != nil {
			return store.Translate(err)
		}
		if f.Tags, err = decodeList(tags); err != nil {
			return err
		}
		byID[id].Forms = append(byID[id].Forms, f)
	}
	return store.Translate(rows.Err())
}

func (d *Dictionary) addSenses(ctx context.Context, idList string, byID map[int64]*Entry) error {
	rows, err := d.db.QueryContext(ctx, `
		SELECT entry_id, sense_index, glosses, pos, misc, notes, fields, dialects, applies_to_kanji, applies_to_kana
		FROM senses
		WHERE entry_id IN (SELECT value FROM json_each(?))
		ORDER BY entry_id, sense_index`, idList)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id    int64
			s     Sense
			lists [8]string
		)
		err := rows.Scan(&id, &s.Index, &lists[0], &lists[1], &lists[2], &lists[3], &lists[4], &lists[5], &lists[6],
			&lists[7])
		if err != nil {
			return store.Translate(err)
		}
		targets := []*[]string{&s.Glosses, &s.PartsOfSpeech, &s.Misc, &s.Notes, &s.Fields, &s.Dialects,
			&s.AppliesToKanji, &s.AppliesToKana}
		for i, target := range targets {
			if *target, err = decodeList(lists[i]); err != nil {
				return err
			}
		}
		byID[id].Senses = append(byID[id].Senses, s)
	}
	return store.Translate(rows.Err())
}

// SensesMatching returns the senses of the entries with the given IDs that have a gloss containing text, ignoring
// ASCII case, in entry and sense order. Unknown IDs are left out.
func (d *Dictionary) SensesMatching(ctx context.Context, ids []int64, text string) ([]SenseRef, error) {
	if len(ids) > maxEntryIDs {
		return nil, fault.Invalid("ids", fmt.Sprintf("has more than %d entries", maxEntryIDs))
	}
	if text == "" || len(ids) == 0 {
		return nil, nil
	}
	idList, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("dictionary: encode entry IDs failed (%v)", err)
	}
	rows, err := d.db.QueryContext(ctx, `
		SELECT s.entry_id, s.sense_index
		FROM senses AS s
		WHERE s.entry_id IN (SELECT value FROM json_each(?1))
			AND EXISTS (SELECT 1 FROM json_each(s.glosses) AS g WHERE g.value LIKE ?2 ESCAPE '\')
		ORDER BY s.entry_id, s.sense_index`, string(idList), page.Pattern(text))
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var found []SenseRef
	for rows.Next() {
		var r SenseRef
		if err := rows.Scan(&r.EntryID, &r.Index); err != nil {
			return nil, store.Translate(err)
		}
		found = append(found, r)
	}
	return found, store.Translate(rows.Err())
}

// searchSQL ranks every entry that matches a search (see search.go): ?1 is the spelling and ?2 its end, ?3 the
// reading and ?4 its end, ?5 the meaning, and ?6 to ?8 LIKE patterns for a meaning containing it anywhere, as a word,
// and as the start of a word. A spelling or reading is found by its index, as a range; a meaning is looked for in
// every sense, the whole gloss list first, as text, so most senses are passed over before their glosses are read.
// Each entry takes its best rank, and the page's rows come after the cursor's (?9, ?10). matched counts them all.
const searchSQL = `
	WITH hits(entry_id, rank) AS (
		SELECT f.entry_id,
			(CASE WHEN f.form = ?1 THEN 0 ELSE 1 END) * 100000000 + (1 - f.common) * 10000000
				+ min(length(f.form), 999) * 1000 + min(f.position, 999)
		FROM entry_forms AS f
		WHERE f.form >= ?1 AND f.form < ?2
		UNION ALL
		SELECT f.entry_id,
			(CASE WHEN f.reading = ?3 THEN 0 ELSE 1 END) * 100000000 + (1 - f.common) * 10000000
				+ min(length(f.reading), 999) * 1000 + min(f.position, 999)
		FROM entry_forms AS f
		WHERE ?3 <> '' AND f.reading >= ?3 AND f.reading < ?4
		UNION ALL
		SELECT s.entry_id,
			(CASE
				WHEN lower(g.value) = ?5 OR lower(g.value) = 'to ' || ?5 THEN 2
				WHEN ' ' || replace(replace(replace(replace(lower(g.value), '(', ' '), ')', ' '), ',', ' '), '-', ' ')
					|| ' ' LIKE ?7 ESCAPE '\' THEN 3
				WHEN ' ' || replace(lower(g.value), '(', ' ') LIKE ?8 ESCAPE '\' THEN 4
				ELSE 5
			END) * 100000000
				+ (1 - (SELECT max(c.common) FROM entry_forms AS c WHERE c.entry_id = s.entry_id)) * 10000000
				+ min(s.sense_index, 999) * 1000 + min(g.key, 999)
		FROM senses AS s, json_each(s.glosses) AS g
		WHERE ?5 <> '' AND s.glosses LIKE ?6 ESCAPE '\' AND g.value LIKE ?6 ESCAPE '\'
	),
	ranked AS (
		SELECT entry_id, min(rank) AS rank, count(*) OVER () AS matched FROM hits GROUP BY entry_id
	)
	SELECT entry_id, rank, matched FROM ranked
	WHERE (rank, entry_id) > (?9, ?10)
	ORDER BY rank, entry_id
	LIMIT ?11`

// Search returns one page of the entries that match q's text, as a word, a reading (in either kana, or in romaji),
// or an English meaning, best first (see search.go), each with all its forms and senses. Total is every entry in the
// dictionary; with no text, nothing matches.
func (d *Dictionary) Search(ctx context.Context, q page.Query) (page.Page[Entry], error) {
	if q.Limit <= 0 || q.Limit > maxEntries*2 {
		return page.Page[Entry]{}, fault.Invalid("limit", fmt.Sprintf("must be 1 to %d", maxEntries*2))
	}
	total, err := d.Size(ctx)
	if err != nil {
		return page.Page[Entry]{}, err
	}
	p := page.Page[Entry]{Items: []Entry{}, Total: total}
	if q.Text == "" {
		return p, nil
	}

	t := termsOf(q.Text)
	after := page.Position{Number: -1}
	if q.After != nil {
		after = *q.After
	}
	meaning := likeEscaper.Replace(t.meaning)
	rows, err := d.db.QueryContext(ctx, searchSQL, t.form, upTo(t.form), t.kana, upTo(t.kana), t.meaning,
		"%"+meaning+"%", "% "+meaning+" %", "% "+meaning+"%", after.Number, after.ID, q.Limit+1)
	if err != nil {
		return page.Page[Entry]{}, store.Translate(err)
	}
	defer rows.Close()
	var (
		ids   []int64
		ranks []int64
	)
	for rows.Next() {
		var id, rank int64
		if err := rows.Scan(&id, &rank, &p.Matched); err != nil {
			return page.Page[Entry]{}, store.Translate(err)
		}
		ids, ranks = append(ids, id), append(ranks, rank)
	}
	if err := rows.Err(); err != nil {
		return page.Page[Entry]{}, store.Translate(err)
	}
	if len(ids) > q.Limit {
		ids, ranks = ids[:q.Limit], ranks[:q.Limit]
		p.Next = q.Next(page.Position{Number: ranks[len(ranks)-1], ID: ids[len(ids)-1]})
	}
	if len(ids) == 0 {
		return p, nil
	}
	if p.Items, err = d.Entries(ctx, ids); err != nil {
		return page.Page[Entry]{}, err
	}
	return p, nil
}

// Size is how many entries the dictionary has. The file never changes while it's open, so it's counted once.
func (d *Dictionary) Size(ctx context.Context) (int, error) {
	d.sizeMu.Lock()
	defer d.sizeMu.Unlock()
	if d.size > 0 {
		return d.size, nil
	}
	err := d.db.QueryRowContext(ctx, `SELECT count(*) FROM entries`).Scan(&d.size)
	if err != nil {
		return 0, store.Translate(err)
	}
	return d.size, nil
}

// GrammarPoint returns the grammar point with the given ID, or an error that wraps fault.ErrNotFound.
func (d *Dictionary) GrammarPoint(ctx context.Context, id string) (GrammarPoint, error) {
	if !ValidGrammarID(id) {
		return GrammarPoint{}, fault.Invalid("id", "must be 1 to 64 characters of a to z, 0 to 9, and -")
	}
	row := d.db.QueryRowContext(ctx, `
		SELECT id, kind, pattern, title, meaning, explanation, coalesce(formation, ''), coalesce(standard_id, '')
		FROM grammar_points
		WHERE id = ?`, id)
	var g GrammarPoint
	err := row.Scan(&g.ID, &g.Kind, &g.Pattern, &g.Title, &g.Meaning, &g.Explanation, &g.Formation, &g.StandardID)
	if err != nil {
		return GrammarPoint{}, store.Translate(err)
	}
	return g, nil
}

// GrammarPoints returns every grammar point: particles, then conjugations, then patterns, each sorted by ID.
func (d *Dictionary) GrammarPoints(ctx context.Context) ([]GrammarPoint, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, kind, pattern, title, meaning, explanation, coalesce(formation, ''), coalesce(standard_id, '')
		FROM grammar_points
		ORDER BY CASE kind WHEN 'particle' THEN 0 WHEN 'conjugation' THEN 1 ELSE 2 END, id`)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	var list []GrammarPoint
	for rows.Next() {
		var g GrammarPoint
		err := rows.Scan(&g.ID, &g.Kind, &g.Pattern, &g.Title, &g.Meaning, &g.Explanation, &g.Formation,
			&g.StandardID)
		if err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, g)
	}
	return list, store.Translate(rows.Err())
}

func decodeList(s string) ([]string, error) {
	var list []string
	if err := json.Unmarshal([]byte(s), &list); err != nil {
		return nil, fmt.Errorf("dictionary: bad list in the database (%v)", err)
	}
	return list, nil
}
