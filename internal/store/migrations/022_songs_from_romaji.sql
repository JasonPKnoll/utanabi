-- Lyrics that came in romaji only are turned into Japanese when the song is added, by the app's best guess at the
-- kanji. The song remembers it, so the song view can say its kanji may be wrong.
ALTER TABLE songs ADD COLUMN from_romaji INTEGER NOT NULL DEFAULT 0 CHECK (from_romaji IN (0, 1));
