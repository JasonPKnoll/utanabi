package jtext

import "testing"

func TestKanaFromRomaji(t *testing.T) {
	t.Parallel()

	tests := []struct {
		word string
		want string
	}{
		{"kokoro", "こころ"},
		{"Kokoro", "こころ"},
		{"shinjitte", "しんじって"},
		{"sinjitte", "しんじって"},
		{"tsuki", "つき"},
		{"tuki", "つき"},
		{"chotto", "ちょっと"},
		{"matcha", "まっちゃ"},
		{"konnichiwa", "こんにちわ"},
		{"kan'i", "かんい"},
		{"kani", "かに"},
		{"hon", "ほん"},
		{"shinpai", "しんぱい"},
		{"haato", "はあと"},
		{"tōkyō", "とうきょう"},
		{"sentaa", "せんたあ"},
		{"sentā", "せんたあ"},
		{"ra-men", "らーめん"},
		{"wo", "を"},
		{"fuyu", "ふゆ"},
		{"jyuu", "じゅう"},
		{"kyou", "きょう"},
	}
	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			t.Parallel()
			got, ok := KanaFromRomaji(tt.word)
			if !ok || got != tt.want {
				t.Errorf("KanaFromRomaji(%q) = %q, %v, want %q", tt.word, got, ok, tt.want)
			}
		})
	}
}

func TestKanaFromRomajiRefusesWhatIsntRomaji(t *testing.T) {
	t.Parallel()

	for _, word := range []string{"love", "the", "baby", "don't", "", "-", "x", "111", "rhythm"} {
		if got, ok := KanaFromRomaji(word); ok {
			t.Errorf("KanaFromRomaji(%q) = %q, want it refused", word, got)
		}
	}
}
