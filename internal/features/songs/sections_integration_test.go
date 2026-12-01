//go:build integration

package songs

import (
	"errors"
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

func TestSQLiteSavesAndReadsSections(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	song, err := repo.AddSong(hana, Song{Title: "歌", Source: "lrclib", SourceRef: "7", Lines: sampleLines()})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	got, err := repo.SongByID(hana, song.ID)
	if err != nil {
		t.Fatalf("SongByID: %v", err)
	}
	if got.Sections != nil {
		t.Errorf("sections before any are saved = %+v, want none", got.Sections)
	}

	sections := []Section{
		section(SectionVerse, 1, 0, 1, false),
		section(SectionChorus, 0, 2, 2, false),
	}
	if err := repo.SaveSections(kaze, song.ID, sections); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze saving a song not in their library: %v, want not found", err)
	}
	if err := repo.SaveSections(hana, song.ID, sections); err != nil {
		t.Fatalf("SaveSections: %v", err)
	}
	// Saving again replaces them.
	if err := repo.SaveSections(hana, song.ID, sections[1:]); err != nil {
		t.Fatalf("SaveSections again: %v", err)
	}
	got, err = repo.SongByID(hana, song.ID)
	if err != nil {
		t.Fatalf("SongByID: %v", err)
	}
	if !reflect.DeepEqual(got.Sections, sections[1:]) {
		t.Errorf("sections = %+v, want %+v", got.Sections, sections[1:])
	}

	// Replacing the song's lines drops its sections, to be worked out again.
	if err := repo.ReplaceLines(hana, song.ID, 0, false, sampleLines()); err != nil {
		t.Fatalf("ReplaceLines: %v", err)
	}
	got, err = repo.SongByID(hana, song.ID)
	if err != nil {
		t.Fatalf("SongByID: %v", err)
	}
	if got.Sections != nil {
		t.Errorf("sections after replacing the lines = %+v, want none", got.Sections)
	}
}
