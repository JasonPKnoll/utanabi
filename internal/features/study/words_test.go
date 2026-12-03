package study

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

type fakeWords struct {
	entries []int64
	page    WordPage
	asked   []WordQuery
	songs   []int64
}

func (f *fakeWords) WordEntries(_ context.Context, songID int64) ([]int64, error) {
	f.songs = append(f.songs, songID)
	return f.entries, nil
}

func (f *fakeWords) WordPage(_ context.Context, q WordQuery) (WordPage, error) {
	f.asked = append(f.asked, q)
	return f.page, nil
}

func TestListWordPageRefusesBadFilters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		req       page.Request
		filters   WordFilters
		wantField string
	}{
		{name: "unknown status", filters: WordFilters{Status: "forgotten"}, wantField: "status"},
		{name: "negative song", filters: WordFilters{SongID: -1}, wantField: "songId"},
		{name: "unknown part of speech", filters: WordFilters{PartOfSpeech: "particle"}, wantField: "partOfSpeech"},
		{name: "unknown sort", req: page.Request{Sort: "added"}, wantField: "sort"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeWords{}
			_, err := ListWordPage(t.Context(), repo, dict, tt.req, tt.filters, 3, time.Unix(1, 0))
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.wantField {
				t.Errorf("err = %v, want invalid %s", err, tt.wantField)
			}
			if len(repo.asked) != 0 {
				t.Errorf("asked the repository %+v, want nothing", repo.asked)
			}
		})
	}
}

func TestListWordPageSearchesMeaningsInTheDictionary(t *testing.T) {
	t.Parallel()

	repo := &fakeWords{entries: []int64{1, 2}}
	_, err := ListWordPage(t.Context(), repo, dict, page.Request{Query: "to stand out"}, WordFilters{SongID: 7}, 3,
		time.Unix(1, 0))
	if err != nil {
		t.Fatalf("ListWordPage: %v", err)
	}
	if !reflect.DeepEqual(repo.songs, []int64{7}) {
		t.Errorf("asked for the entries of songs %v, want 7's", repo.songs)
	}
	if len(repo.asked) != 1 || !reflect.DeepEqual(repo.asked[0].Meanings, []SenseKey{{EntryID: 1, SenseIndex: 1}}) {
		t.Errorf("asked %+v, want the page with 光る's second meaning matched", repo.asked)
	}
	if q := repo.asked[0]; q.Goal != 3 || !q.Now.Equal(time.Unix(1, 0)) || q.Limit != 50 || q.Sort != WordSortDue {
		t.Errorf("query = %+v, want goal 3, now, 50 due first", q)
	}
}

func TestListWordPageAsksMeaningsOnlyForLatinText(t *testing.T) {
	t.Parallel()

	for _, query := range []string{"", "こころ", "心 ２"} {
		repo := &fakeWords{entries: []int64{1}}
		if _, err := ListWordPage(t.Context(), repo, dict, page.Request{Query: query}, WordFilters{}, 3,
			time.Unix(1, 0)); err != nil {
			t.Fatalf("ListWordPage(%q): %v", query, err)
		}
		if len(repo.songs) != 0 || repo.asked[0].Meanings != nil {
			t.Errorf("search %q looked up meanings: songs %v, meanings %v", query, repo.songs, repo.asked[0].Meanings)
		}
	}
}

func TestListWordPageSchedulesEachWord(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	learned := now.Add(-2 * time.Hour)
	repo := &fakeWords{page: WordPage{Items: []ListedWord{
		{EntryID: 1, SenseIndex: 1, Status: StatusLearned, Progress: Progress{Streak: 3, Right: 3, ReviewedAt: learned}},
		{EntryID: 2, Status: StatusNew},
	}}}
	p, err := ListWordPage(t.Context(), repo, dict, page.Request{}, WordFilters{}, 3, now)
	if err != nil {
		t.Fatalf("ListWordPage: %v", err)
	}
	if p.Goal != 3 {
		t.Errorf("Goal = %d, want 3, the streak each word is a step toward", p.Goal)
	}
	shine, who := p.Items[0], p.Items[1]
	if shine.Meaning != "to stand out" || !shine.Progress.Learned || shine.Progress.Due ||
		shine.Progress.DueAt != learned.Add(24*time.Hour).UnixMilli() {
		t.Errorf("光る = %+v, want its second meaning, learned, due a day after", shine)
	}
	if who.Meaning != "who" || who.Progress.Due || who.Progress.Learned {
		t.Errorf("だれ = %+v, want its meaning, new, and not due", who)
	}
}

func TestReviewGapSQLFollowsTheSchedule(t *testing.T) {
	t.Parallel()

	want := "CASE min(p.streak - ?2, 5) WHEN 0 THEN 86400000 WHEN 1 THEN 259200000 WHEN 2 THEN 604800000" +
		" WHEN 3 THEN 1209600000 WHEN 4 THEN 2592000000 ELSE 7776000000 END"
	if got := reviewGapSQL(); got != want {
		t.Errorf("reviewGapSQL() = %q, want %q", got, want)
	}
}
