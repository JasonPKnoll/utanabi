package jtext_test

import (
	"strings"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

func TestLooksJapanese(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want bool
	}{
		{"Japanese with kanji and kana", "夜の空に星が光る 君の声を探している 遠く離れた街で", true},
		{"Japanese heavy in kanji", "東京駅前交差点で待ち合わせて 新宿南口改札を出た", true},
		{"Chinese, a long song", strings.Repeat("我们一起走过的路 ", 20), false},
		{"Chinese, all kanji", "我们一起走过的路 你说过的话 我都记得 时间过得很快", false},
		{"Chinese with English", "我想要买一个梦 baby 我想要买一个梦 你在哪里", false},
		{"a few kanji and no kana", "愛 love 夢", true},
		{"English", "It doesn't matter if it's Sunday", true},
		{"Korean", "사랑해 너를 사랑해", true},
	}
	for _, tt := range tests {
		if got := jtext.LooksJapanese(tt.text); got != tt.want {
			t.Errorf("%s: LooksJapanese = %v, want %v", tt.name, got, tt.want)
		}
	}
}
