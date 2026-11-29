package study

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

type fakePathRepo struct {
	fakeRepo
	lines        []PathLine
	sections     []PathSection
	lineProgress map[int64]Progress
	refs         []LineRef
}

func (f *fakePathRepo) SongLines(context.Context, int64) (string, []PathLine, []PathSection, error) {
	return "星の歌", f.lines, f.sections, nil
}

func (f *fakePathRepo) LineCards(_ context.Context, refs []LineRef, _ time.Time) ([]StoredLineCard, error) {
	f.refs = refs
	cards := make([]StoredLineCard, len(refs))
	for i := range refs {
		id := int64(500 + i)
		cards[i] = StoredLineCard{ID: id, Progress: f.lineProgress[id]}
	}
	return cards, nil
}

// A verse, a chorus with a short line in it, another verse, and the chorus again: 歌 is sung in the first verse and
// the chorus, 星 only in the chorus sung again, and 道 in the second verse.
func pathSong() *fakePathRepo {
	return &fakePathRepo{
		lines: []PathLine{
			{ID: 10, Position: 0, Text: "一行目の歌"},
			{ID: 11, Position: 1, Text: "二行目の歌"},
			{ID: 12, Position: 2, Text: "サビの歌"},
			{ID: 13, Position: 3, Text: "ない"},
			{ID: 14, Position: 4, Text: "サビの終わり"},
			{ID: 15, Position: 5, Text: "三行目の道"},
			{ID: 16, Position: 6, Text: "サビの歌！"},
		},
		sections: []PathSection{
			{Kind: "verse", Label: "Verse 1", FirstLine: 0, LastLine: 1},
			{Kind: "chorus", Label: "Chorus", FirstLine: 2, LastLine: 4},
			{Kind: "verse", Label: "Verse 2", FirstLine: 5, LastLine: 5},
			{Kind: "chorus", Label: "Chorus", FirstLine: 6, LastLine: 6},
		},
		fakeRepo: fakeRepo{words: []SongWord{
			{EntryID: 1, Lemma: "歌", LineID: 10},
			{EntryID: 1, Lemma: "歌", LineID: 12},
			{EntryID: 3, Lemma: "道", LineID: 15},
			{EntryID: 2, Lemma: "星", LineID: 16},
		}},
	}
}

func TestSongPathLearnsTheChorusFirstALineAtATime(t *testing.T) {
	t.Parallel()

	repo := pathSong()
	got, err := SongPath(t.Context(), repo, 1, 3, time.Now())
	if err != nil {
		t.Fatalf("SongPath: %v", err)
	}
	type step struct {
		lines []int
		text  string
		words []int64
	}
	var steps []step
	for _, s := range got.Steps {
		steps = append(steps, step{s.Lines, s.Text, s.Words})
	}
	// Word cards are made in the order they're sung: 歌 100, 道 101, 星 102. 星 is sung only in the chorus sung again,
	// which is the first chorus's line, so it's learned there.
	want := []step{
		{[]int{2}, "サビの歌", []int64{100, 102}},
		{[]int{3, 4}, "ない / サビの終わり", []int64{}},
		{[]int{0}, "一行目の歌", []int64{}},
		{[]int{1}, "二行目の歌", []int64{}},
		{[]int{5}, "三行目の道", []int64{101}},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Errorf("steps =\n  %+v\nwant\n  %+v", steps, want)
	}
	var parts []string
	for _, p := range got.Parts {
		parts = append(parts, p.Label)
	}
	// The chorus sung again has no lines of its own to learn, so it isn't a part.
	if want := []string{"Chorus", "Verse 1", "Verse 2"}; !reflect.DeepEqual(parts, want) {
		t.Errorf("parts = %v, want %v", parts, want)
	}
	if want := (LineRef{LineID: 13, Label: "ない / サビの終わり"}); repo.refs[1] != want {
		t.Errorf("the joined step's line card = %+v, want %+v", repo.refs[1], want)
	}
}

func TestSongPathCountsAStepLearnedWithItsLineAndWords(t *testing.T) {
	t.Parallel()

	repo := pathSong()
	learned := Progress{Streak: 3, Right: 3}
	// The first step's line card, and both its words, 歌 and 星; the second step's line card, which has no words.
	repo.lineProgress = map[int64]Progress{500: learned, 501: learned}
	repo.progress = map[int64]Progress{100: learned, 102: {Streak: 2, Right: 2}}
	got, err := SongPath(t.Context(), repo, 1, 3, time.Now())
	if err != nil {
		t.Fatalf("SongPath: %v", err)
	}
	if got.Steps[0].Learned {
		t.Error("the first step is learned with 星 not yet learned")
	}
	if !got.Steps[1].Learned || got.Parts[0].Learned != 1 {
		t.Errorf("second step learned = %v, chorus learned = %d; want the step learned, and 1 in the chorus",
			got.Steps[1].Learned, got.Parts[0].Learned)
	}

	repo.progress[102] = learned
	got, err = SongPath(t.Context(), repo, 1, 3, time.Now())
	if err != nil {
		t.Fatalf("SongPath: %v", err)
	}
	if !got.Steps[0].Learned || got.Parts[0].Learned != 2 {
		t.Errorf("with 星 learned: first step learned = %v, chorus learned = %d; want true, 2",
			got.Steps[0].Learned, got.Parts[0].Learned)
	}
}

func TestSongPathOfASongWithoutPartsIsOnePart(t *testing.T) {
	t.Parallel()

	repo := pathSong()
	repo.sections = nil
	got, err := SongPath(t.Context(), repo, 1, 3, time.Now())
	if err != nil {
		t.Fatalf("SongPath: %v", err)
	}
	if len(got.Parts) != 1 || got.Parts[0].Label != "The song" || got.Steps[0].Text != "一行目の歌" {
		t.Errorf("parts = %+v, first step %q; want the song in one part, in order", got.Parts, got.Steps[0].Text)
	}
}

func TestSongPathRefusesABadSong(t *testing.T) {
	t.Parallel()

	var invalid *fault.InvalidError
	if _, err := SongPath(t.Context(), pathSong(), 0, 3, time.Now()); !errors.As(err, &invalid) {
		t.Errorf("err = %v, want invalid", err)
	}
}

func TestIsShort(t *testing.T) {
	t.Parallel()

	tests := []struct {
		text string
		want bool
	}{
		{"ない", true},
		{"ない ない", true},
		{"Yeah", true},
		{"Oh oh!", true},
		{"サビの歌", false},
		{"夜に駆ける", false},
		{"Hello world", false},
	}
	for _, tt := range tests {
		if got := isShort(tt.text); got != tt.want {
			t.Errorf("isShort(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}
