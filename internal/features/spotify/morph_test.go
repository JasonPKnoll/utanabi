package spotify

import (
	"context"
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/dictionary"

	"github.com/JasonPKnoll/utanabi/internal/common/morph"
)

func TestMorphWritesNamesInRomaji(t *testing.T) {
	t.Parallel()

	m := NewMorph(morph.New(), nil)
	tests := []struct{ in, want string }{
		{in: "私生活", want: "shiseikatsu"},
		{in: "東京事変", want: "toukyou jihen"},
		{in: "夜に駆ける", want: "yoru ni kakeru"},
		{in: "死ぬのがいいわ", want: "shinu no ga ii wa"},
		{in: "Lost Umbrella", want: "Lost Umbrella"},
	}
	for _, tt := range tests {
		got, err := m.Romaji(t.Context(), tt.in)
		if err != nil {
			t.Fatalf("Romaji(%q): %v", tt.in, err)
		}
		if len(got) != 1 || got[0] != tt.want {
			t.Errorf("Romaji(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// fakeWords has 隙, read すき, げき, and ひま, and 東京, read only とうきょう.
type fakeWords struct{}

func (fakeWords) Lookup(_ context.Context, form, _ string) ([]dictionary.Entry, error) {
	switch form {
	case "隙":
		return []dictionary.Entry{{ID: 1, Forms: []dictionary.Form{
			{Text: "隙", Reading: "すき", Kanji: true}, {Text: "隙", Reading: "げき", Kanji: true},
			{Text: "透き", Reading: "すき", Kanji: true}, {Text: "すき", Reading: "すき"},
		}}, {ID: 2, Forms: []dictionary.Form{{Text: "隙", Reading: "ひま", Kanji: true}}}}, nil
	case "東京":
		return []dictionary.Entry{{ID: 3, Forms: []dictionary.Form{{Text: "東京", Reading: "とうきょう", Kanji: true}}}}, nil
	}
	return nil, nil
}

func TestMorphReadsAKanjiWordEveryWayJMdictDoes(t *testing.T) {
	t.Parallel()

	m := &Morph{analyzer: morph.New(), words: fakeWords{}}
	tests := []struct {
		in   string
		want []string
	}{
		// The analyzer's reading first, then the others, each once.
		{in: "隙", want: []string{"hima", "suki", "geki"}},
		{in: "東京", want: []string{"toukyou"}},
		{in: "Lost Umbrella", want: []string{"Lost Umbrella"}},
	}
	for _, tt := range tests {
		got, err := m.Romaji(t.Context(), tt.in)
		if err != nil {
			t.Fatalf("Romaji(%q): %v", tt.in, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Romaji(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
