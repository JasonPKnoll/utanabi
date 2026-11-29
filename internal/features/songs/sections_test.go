package songs

import (
	"fmt"
	"strings"
	"testing"
)

// linesOfStanzas makes a song's lines from its stanzas, each a list of its lines' text.
func linesOfStanzas(stanzas ...[]string) []Line {
	var lines []Line
	for st, texts := range stanzas {
		for _, t := range texts {
			lines = append(lines, Line{Position: len(lines), Stanza: st, Text: t})
		}
	}
	return lines
}

// shape writes sections the way the tests read them: Verse 1[0-1] → Chorus again[4-5].
func shape(sections []Section) string {
	parts := make([]string, len(sections))
	for i, s := range sections {
		again := ""
		if s.Again {
			again = " again"
		}
		parts[i] = fmt.Sprintf("%s%s[%d-%d]", s.Label, again, s.FirstLine, s.LastLine)
	}
	return strings.Join(parts, " → ")
}

func TestFindSections(t *testing.T) {
	t.Parallel()

	chorus := []string{"わたしの最後はあなたがいい", "あなたとこのままおサラバするより"}
	tests := []struct {
		name    string
		stanzas [][]string
		want    string
	}{
		{
			name:    "a chorus sung word for word between verses",
			stanzas: [][]string{{"一行目", "二行目"}, chorus, {"三行目", "四行目"}, chorus},
			want:    "Verse 1[0-1] → Chorus[2-3] → Verse 2[4-5] → Chorus again[6-7]",
		},
		{
			name: "a chorus that keeps its hook and changes its words",
			stanzas: [][]string{
				{"一行目", "二行目"},
				{"はぁ？うっせぇわ", "あなたが思うより", "健康です"},
				{"三行目", "四行目"},
				{"はぁ？うっせぇわ", "違う言葉", "また違う言葉"},
			},
			want: "Verse 1[0-1] → Chorus[2-4] → Verse 2[5-6] → Chorus[7-9]",
		},
		{
			name:    "a short opening stanza is the intro, and what follows the last chorus the outro",
			stanzas: [][]string{{"正しさとは"}, {"一行目", "二行目"}, chorus, {"三行目", "四行目"}, chorus, {"終わり"}},
			want:    "Intro[0-0] → Verse 1[1-2] → Chorus[3-4] → Verse 2[5-6] → Chorus again[7-8] → Outro[9-9]",
		},
		{
			name: "a short stanza between the later choruses is the bridge",
			stanzas: [][]string{
				{"一", "二", "三"}, chorus, {"四", "五", "六"}, chorus, {"七"}, chorus,
			},
			want: "Verse 1[0-2] → Chorus[3-4] → Verse 2[5-7] → Chorus again[8-9] → Bridge[10-10] → Chorus again[11-12]",
		},
		{
			name: "the stanza sung before each chorus is the pre-chorus",
			stanzas: [][]string{
				{"一", "二"}, {"もうすぐ", "来るよ"}, {"サビだ", "サビだよ", "サビ"},
				{"三", "四"}, {"もうすぐ", "来るよ"}, {"サビだ", "サビだよ", "サビ"},
			},
			want: "Verse 1[0-1] → Chorus[2-6] → Verse 2[7-8] → Chorus again[9-13]",
		},
		{
			name:    "a song with no chorus is a verse a stanza",
			stanzas: [][]string{{"一", "二"}, {"三"}, {"四", "五"}},
			want:    "Verse 1[0-1] → Verse 2[2-2] → Verse 3[3-4]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := shape(findSections(linesOfStanzas(tt.stanzas...))); got != tt.want {
				t.Errorf("findSections =\n  %s\nwant\n  %s", got, tt.want)
			}
		})
	}
}

func TestFindSectionsOfNoLines(t *testing.T) {
	t.Parallel()

	if got := findSections(nil); got != nil {
		t.Errorf("findSections(nil) = %+v, want none", got)
	}
}
