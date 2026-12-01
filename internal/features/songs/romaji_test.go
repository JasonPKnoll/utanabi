package songs

import (
	"reflect"
	"testing"
)

func TestAddSongTurnsRomajiLyricsIntoJapanese(t *testing.T) {
	t.Parallel()

	analyzer := fakeAnalyzer{kanji: map[string]string{
		"あめ が ふって いる": "雨が降っている", "そら を みあげた": "空を見上げた", "はあと": "ハート",
		"め にぎって": "目握って", "きみ に あいたい": "君に会いたい",
	}}
	lyrics := "Ame ga futte iru\nSora wo miageta (kimi ni aitai)\n\nHaato, haato, me nigitte, love me?"
	repo := newFakeRepo()
	got, err := AddSong(t.Context(), repo, analyzer, newFakeDictionary(t), NewSong{Title: "Rain", Lyrics: lyrics})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	var texts []string
	for _, l := range got.Lines {
		texts = append(texts, l.Text)
	}
	want := []string{"雨が降っている", "空を見上げた (君に会いたい)", "ハート ハート 目握って love me?"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("lines = %q, want %q", texts, want)
	}
	if !got.FromRomaji || !repo.added[0].FromRomaji {
		t.Error("FromRomaji = false, want the song marked as turned from romaji")
	}
	if got.Lines[2].Stanza != 1 {
		t.Errorf("stanza of the last line = %d, want the verse break kept", got.Lines[2].Stanza)
	}
}

func TestLyricsThatArentRomajiStayAsWritten(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		lyrics string
	}{
		{"English", "I walked along the river\nAnd the night was cold and clear\nNo one came to find me there"},
		{"Japanese with romaji in it", "君の声を探している\nkokoro wo kudasai kokoro wo kudasai kokoro"},
		{"too few words to tell", "kokoro\nsora"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			analyzer := fakeAnalyzer{kanji: map[string]string{"こころ": "心", "そら": "空"}}
			got, err := AddSong(t.Context(), newFakeRepo(), analyzer, noMeanings(t), NewSong{Title: "x", Lyrics: tt.lyrics})
			if err != nil {
				t.Fatalf("AddSong: %v", err)
			}
			if got.FromRomaji {
				t.Errorf("FromRomaji = true for %q, want false", tt.lyrics)
			}
			for _, l := range got.Lines {
				if l.Text == "心" || l.Text == "空" {
					t.Errorf("line %q was rewritten", l.Text)
				}
			}
		})
	}
}

func TestRomajiPiecesKeepEnglishBesideEnglish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		line        string
		wantPhrases []string
		wantText    string
	}{
		{"love me tender", nil, "love me tender"},
		{"me wo tojite", []string{"め を とじて"}, "<め を とじて>"},
		{"Ban-banzai (One-one-one)", []string{"ばん", "ばんざい"}, "<ばん>-<ばんざい> (One-one-one)"},
		{"so long, sayonara", []string{"さよなら"}, "so long <さよなら>"},
		{"Shinjitte! Oh baby", []string{"しんじって"}, "<しんじって>! Oh baby"},
		{"kan'i na hon", []string{"かんい な ほん"}, "<かんい な ほん>"},
		{"kimi wa umi e", []string{"きみ は うみ へ"}, "<きみ は うみ へ>"},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			pieces, phrases := romajiPieces(tt.line, nil)
			if !reflect.DeepEqual(phrases, tt.wantPhrases) {
				t.Errorf("phrases = %q, want %q", phrases, tt.wantPhrases)
			}
			marked := make([]string, len(phrases))
			for i, p := range phrases {
				marked[i] = "<" + p + ">"
			}
			if got := joinPieces(pieces, marked); got != tt.wantText {
				t.Errorf("joined = %q, want %q", got, tt.wantText)
			}
		})
	}
}
