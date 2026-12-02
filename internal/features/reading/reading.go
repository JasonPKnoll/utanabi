// Package reading keeps each owner's reading settings: how a song's Japanese is written, how much English shows, and
// whether romaji shows, in which style. It's one saved setting, which the song's Reading sheet and You › Reading
// both show and change.
package reading

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// Settings is how the song view writes a song's lyrics.
type Settings struct {
	// Japanese is how the Japanese is written: "furigana" (readings over the kanji), "kanji" (kanji only), or "kana"
	// (kana only, the kanji written in their readings).
	Japanese string `json:"japanese"`
	// English is how much English shows: "off", "lines" (each line as a sentence), or "words" (each word's English
	// under it).
	English string `json:"english"`
	// Romaji is whether each line shows in Latin letters too. It's off unless chosen.
	Romaji bool `json:"romaji"`
	// RomajiStyle is how romaji writes a long vowel: "macrons" (tōkyō) or "spelled" kana by kana (toukyou). It's kept
	// while romaji is off, so turning it on again brings back the style chosen.
	RomajiStyle string `json:"romajiStyle"`
}

// Saved is the caller's reading settings, and whether they were ever saved: with nothing saved, they're the defaults,
// and the app may carry over what a device remembered from before the settings were kept here.
type Saved struct {
	Settings
	Saved bool `json:"saved"`
}

// Defaults are the settings until someone chooses: furigana, no English, and no romaji (tōkyō when it's turned on).
func Defaults() Settings {
	return Settings{Japanese: "furigana", English: "off", Romaji: false, RomajiStyle: "macrons"}
}

// Repository keeps the caller's reading settings.
type Repository interface {
	// Settings returns the caller's settings, and false when they never saved any.
	Settings(ctx context.Context) (Settings, bool, error)
	// SaveSettings keeps the caller's settings, in place of any saved before.
	SaveSettings(ctx context.Context, s Settings) error
}

// Get returns your reading settings, or the defaults when you never chose.
func Get(ctx context.Context, repo Repository) (Saved, error) {
	s, ok, err := repo.Settings(ctx)
	if err != nil {
		return Saved{}, err
	}
	if !ok {
		return Saved{Settings: Defaults()}, nil
	}
	return Saved{Settings: s, Saved: true}, nil
}

// Set keeps your reading settings, every one of them, after checking each is one of its choices.
func Set(ctx context.Context, repo Repository, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	return repo.SaveSettings(ctx, s)
}

// Validate returns a fault.InvalidError naming the first setting that isn't one of its choices.
func (s Settings) Validate() error {
	switch {
	case s.Japanese != "furigana" && s.Japanese != "kanji" && s.Japanese != "kana":
		return fault.Invalid("japanese", "must be furigana, kanji, or kana")
	case s.English != "off" && s.English != "lines" && s.English != "words":
		return fault.Invalid("english", "must be off, lines, or words")
	case s.RomajiStyle != "macrons" && s.RomajiStyle != "spelled":
		return fault.Invalid("romajiStyle", "must be macrons or spelled")
	}
	return nil
}
