package dictionary

import "testing"

func TestTermsOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		text string
		want searchTerms
	}{
		{text: "空", want: searchTerms{form: "空"}},
		{text: "そら", want: searchTerms{form: "そら", kana: "そら"}},
		{text: "ソラ", want: searchTerms{form: "ソラ", kana: "そら"}},
		{text: "スーパー", want: searchTerms{form: "スーパー", kana: "すーぱー"}},
		{text: "Sora", want: searchTerms{form: "Sora", kana: "そら", meaning: "sora"}},
		{text: "sky", want: searchTerms{form: "sky", meaning: "sky"}},
		{text: "to eat", want: searchTerms{form: "to eat", meaning: "to eat"}},
		{text: "a", want: searchTerms{form: "a"}},
		{text: "食べる", want: searchTerms{form: "食べる"}},
	}
	for _, tt := range tests {
		if got := termsOf(tt.text); got != tt.want {
			t.Errorf("termsOf(%q) = %+v, want %+v", tt.text, got, tt.want)
		}
	}
}
