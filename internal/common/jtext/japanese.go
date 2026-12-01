package jtext

import "unicode"

// LooksJapanese reports whether text reads as Japanese rather than Chinese. Both write with kanji (Han characters),
// but Japanese writes its grammar in kana, so any length of it has plenty of kana, and Chinese has none. Text with at
// least 10 kanji and kana under 1 in 20 of its kanji and kana together isn't Japanese. Text with fewer kanji, or
// none, such as English or Korean, isn't judged: nothing in it would be read as Japanese anyway.
func LooksJapanese(text string) bool {
	han, kana := 0, 0
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana++
		}
	}
	if han < 10 {
		return true
	}
	return kana*20 >= han+kana
}
