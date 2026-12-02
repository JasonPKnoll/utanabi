package page

import (
	"reflect"
	"testing"
)

func TestPattern(t *testing.T) {
	t.Parallel()

	tests := []struct {
		term string
		want string
	}{
		{term: "夜", want: "%夜%"},
		{term: "100%", want: `%100\%%`},
		{term: "a_b", want: `%a\_b%`},
		{term: `C:\songs`, want: `%C:\\songs%`},
	}
	for _, tt := range tests {
		if got := Pattern(tt.term); got != tt.want {
			t.Errorf("Pattern(%q) = %q, want %q", tt.term, got, tt.want)
		}
	}
}

func TestTerms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "no search", text: "", want: nil},
		{name: "kanji alone", text: "夜", want: []string{"夜"}},
		{name: "hiragana finds katakana", text: "よる", want: []string{"よる", "ヨル"}},
		{name: "katakana finds hiragana", text: "ヨル", want: []string{"ヨル", "よる"}},
		{name: "romaji finds kana", text: "sakura", want: []string{"sakura", "さくら", "サクラ"}},
		{name: "romaji words join", text: "yoru ni", want: []string{"yoru ni", "よるに", "ヨルニ"}},
		{name: "English stays English", text: "love song", want: []string{"love song"}},
		{name: "one letter is too little", text: "a", want: []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Terms(tt.text); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Terms(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
