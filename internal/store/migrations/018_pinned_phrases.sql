-- Phrases you pin to practise: a run of a song's lyrics, from part of one line to across a few, with your own note
-- of what it means and your progress on it, as a card is learned.
--
-- A phrase is kept by the song and its lines' positions, not by line IDs, and with a copy of its text, so it
-- survives the song being built again. The app shows it from the lines while their text still matches the copy, and
-- from the copy alone when it doesn't. first_char and end_char count characters (code points) into the first line
-- and the last: the phrase runs from first_char in first_line up to, not including, end_char in last_line.
CREATE TABLE pinned_phrases (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    owner       INTEGER NOT NULL CHECK (owner >= 0),
    song_id     INTEGER NOT NULL REFERENCES songs (id) ON DELETE CASCADE,
    first_line  INTEGER NOT NULL CHECK (first_line >= 0),
    first_char  INTEGER NOT NULL CHECK (first_char >= 0),
    -- Four lines at most: a sentence, not a verse.
    last_line   INTEGER NOT NULL CHECK (last_line BETWEEN first_line AND first_line + 3),
    end_char    INTEGER NOT NULL CHECK (end_char > 0),
    text        TEXT    NOT NULL CHECK (length(text) BETWEEN 1 AND 1000),
    note        TEXT    CHECK (note IS NULL OR length(note) BETWEEN 1 AND 500),
    -- Progress, as card_progress keeps it for cards: a right answer adds one to streak, a wrong one puts it back to 0.
    streak      INTEGER NOT NULL DEFAULT 0 CHECK (streak >= 0),
    right_count INTEGER NOT NULL DEFAULT 0 CHECK (right_count >= 0),
    wrong_count INTEGER NOT NULL DEFAULT 0 CHECK (wrong_count >= 0),
    reviewed_at INTEGER CHECK (reviewed_at IS NULL OR reviewed_at > 0),
    created_at  INTEGER NOT NULL CHECK (created_at > 0),
    CHECK (last_line > first_line OR end_char > first_char),
    CHECK (streak <= right_count),
    -- Answered at least once exactly when it has a time it was last answered.
    CHECK ((reviewed_at IS NULL) = (right_count + wrong_count = 0)),
    UNIQUE (owner, song_id, first_line, first_char, last_line, end_char)
) STRICT;

CREATE INDEX pinned_phrases_by_song ON pinned_phrases (owner, song_id);

-- An owner other than the device must be a user.
CREATE TRIGGER pinned_phrases_owner_insert BEFORE INSERT ON pinned_phrases
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: pinned_phrases.owner is not a user');
END;

CREATE TRIGGER pinned_phrases_owner_update BEFORE UPDATE OF owner ON pinned_phrases
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: pinned_phrases.owner is not a user');
END;

-- A song let go from your library takes the phrases you pinned from it, and removing a user takes all of theirs.
CREATE TRIGGER library_songs_delete_pins AFTER DELETE ON library_songs
BEGIN
    DELETE FROM pinned_phrases WHERE owner = OLD.owner AND song_id = OLD.song_id;
END;

CREATE TRIGGER users_delete_pins AFTER DELETE ON users
BEGIN
    DELETE FROM pinned_phrases WHERE owner = OLD.id;
END;
