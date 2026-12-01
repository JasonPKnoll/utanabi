package morph

import (
	"reflect"
	"testing"
)

func TestToKanji(t *testing.T) {
	t.Parallel()

	phrases := []string{"こころ を ください", "はあと", "あめ が ふって いる", "わたし は", "べいびい", "もったいない"}
	spellings := map[string]Spelling{
		"心": {Common: true}, "空": {Common: true}, "雨": {Common: true}, "私": {Common: true},
		"見上げる": {Common: true}, "降る": {Common: true}, "下さい": {Common: true, UsuallyKana: true},
		"勿体無い": {UsuallyKana: true},
	}
	got, err := New().ToKanji(phrases, spellings)
	if err != nil {
		t.Fatalf("ToKanji: %v", err)
	}
	want := []string{"心をください", "ハート", "雨が降っている", "私は", "ベイビー", "もったいない"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ToKanji(%q) = %q, want %q", phrases, got, want)
	}
}

func TestToKanjiWithoutSpellingsKeepsTheDictionarysChoice(t *testing.T) {
	t.Parallel()

	got, err := New().ToKanji([]string{"こころ を ください"}, nil)
	if err != nil {
		t.Fatalf("ToKanji: %v", err)
	}
	if want := []string{"心を下さい"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ToKanji without spellings = %q, want %q", got, want)
	}
}
