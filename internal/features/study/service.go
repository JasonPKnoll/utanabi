package study

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Service is the bound Wails service for flashcards. Every exported method here is callable by the frontend.
type Service struct {
	repo ServiceRepository
	dict WordDictionary
	goal int
	now  func() time.Time
}

// ServiceRepository is everything the service keeps: cards, paths, pinned phrases, and your days.
type ServiceRepository interface {
	PathRepository
	PhraseRepository
	ProgressRepository
	WordRepository
	DayRepository
	TodayRepository
}

// NewService returns the study service. goal is how many right answers in a row learn a card.
func NewService(repo ServiceRepository, dict WordDictionary, goal int) *Service {
	return &Service{repo: repo, dict: dict, goal: goal, now: time.Now}
}

// Deck returns a song's flashcards with your progress on each, making cards for words that don't have one yet.
func (s *Service) Deck(ctx context.Context, songID int64) (Deck, error) {
	deck, err := SongDeck(ctx, s.repo, s.dict, songID, s.goal, s.now())
	return deck, app.Fail(ctx, err)
}

// Path returns a song as steps to learn a line at a time, chorus first, with your progress, making the cards they
// need that don't exist yet.
func (s *Service) Path(ctx context.Context, songID int64) (Path, error) {
	path, err := SongPath(ctx, s.repo, songID, s.goal, s.now())
	return path, app.Fail(ctx, err)
}

// Answer records whether you answered a card right, and returns its progress now.
func (s *Service) Answer(ctx context.Context, cardID int64, right bool) (Progress, error) {
	p, err := Answer(ctx, s.repo, s.repo, cardID, right, s.goal, s.now())
	return p, app.Fail(ctx, err)
}

// Pin pins a run of a song's lyrics to practise, widened to whole words, and returns it.
func (s *Service) Pin(ctx context.Context, req PinRequest) (Phrase, error) {
	p, err := Pin(ctx, s.repo, s.dict, req, s.goal, s.now())
	return p, app.Fail(ctx, err)
}

// Pinned returns the phrases pinned from every song in your library, newest first, with the streak that learns one.
func (s *Service) Pinned(ctx context.Context) (Pins, error) {
	pins, err := AllPhrases(ctx, s.repo, s.dict, s.goal, s.now())
	return pins, app.Fail(ctx, err)
}

// SongPinned returns the phrases pinned from one song, newest first.
func (s *Service) SongPinned(ctx context.Context, songID int64) ([]Phrase, error) {
	list, err := SongPhrases(ctx, s.repo, s.dict, songID, s.goal, s.now())
	return list, app.Fail(ctx, err)
}

// PinCount says how many phrases are pinned, and how many are due to practise now.
func (s *Service) PinCount(ctx context.Context) (PinCount, error) {
	count, err := CountPins(ctx, s.repo, s.goal, s.now())
	return count, app.Fail(ctx, err)
}

// SetPhraseNote replaces a pinned phrase's note, or clears it.
func (s *Service) SetPhraseNote(ctx context.Context, id int64, note string) error {
	return app.Fail(ctx, SetNote(ctx, s.repo, id, note))
}

// Unpin takes a phrase off your pinned lines, kept a while for Repin.
func (s *Service) Unpin(ctx context.Context, id int64) error {
	return app.Fail(ctx, Unpin(ctx, s.repo, id, s.now()))
}

// Repin brings back a phrase you unpinned, as Undo does, with its note and progress.
func (s *Service) Repin(ctx context.Context, id int64) (Phrase, error) {
	p, err := Repin(ctx, s.repo, s.dict, id, s.goal, s.now())
	return p, app.Fail(ctx, err)
}

// AnswerPhrase records whether you knew a pinned phrase, and returns your progress on it now.
func (s *Service) AnswerPhrase(ctx context.Context, id int64, right bool) (Progress, error) {
	p, err := AnswerPhrase(ctx, s.repo, s.repo, id, right, s.goal, s.now())
	return p, app.Fail(ctx, err)
}

// LibraryProgress returns how many of each song's words you've learned, for the library's list.
func (s *Service) LibraryProgress(ctx context.Context) ([]SongProgress, error) {
	list, err := LibraryProgress(ctx, s.repo, s.goal)
	return list, app.Fail(ctx, err)
}

// WordPage returns one page of your words: every word meaning in your songs and every word you've practised, searched
// by word, reading (in either kana script or romaji), or English meaning, filtered by status, song, and part of
// speech, sorted due first or by reading, and counted by status.
func (s *Service) WordPage(ctx context.Context, req page.Request, filters WordFilters) (WordPage, error) {
	p, err := ListWordPage(ctx, s.repo, s.dict, req, filters, s.goal, s.now())
	return p, app.Fail(ctx, err)
}

// Today returns your daily goal, the cards you've answered today, and your streak of days meeting the goal.
func (s *Service) Today(ctx context.Context) (Today, error) {
	t, err := StudyToday(ctx, s.repo, s.now())
	return t, app.Fail(ctx, err)
}

// SetDailyGoal sets how many cards you mean to answer a day, from 1 to 500.
func (s *Service) SetDailyGoal(ctx context.Context, goal int) error {
	return app.Fail(ctx, SetDailyGoal(ctx, s.repo, goal))
}

// SetTimeZone sets the time zone your days run in, an IANA name such as Asia/Tokyo, as your device reports it.
func (s *Service) SetTimeZone(ctx context.Context, zone string) error {
	return app.Fail(ctx, SetTimeZone(ctx, s.repo, zone))
}

// Due says how many word cards are due to review now, and how many pinned lines to practise.
func (s *Service) Due(ctx context.Context) (DueCount, error) {
	due, err := CountDue(ctx, s.repo, s.repo, s.goal, s.now())
	return due, app.Fail(ctx, err)
}

// Overview returns Learn's summary: your words counted by status, your pinned lines, and the songs you're studying,
// the most recently studied first.
func (s *Service) Overview(ctx context.Context) (Overview, error) {
	o, err := LearnOverview(ctx, s.repo, s.goal, s.now())
	return o, app.Fail(ctx, err)
}

// Review returns today's review: the word cards due now across your songs, the longest due first, with how many are
// due in all and how many pinned lines are due after them.
func (s *Service) Review(ctx context.Context) (Review, error) {
	r, err := TodaysReview(ctx, s.repo, s.dict, s.goal, s.now())
	return r, app.Fail(ctx, err)
}
