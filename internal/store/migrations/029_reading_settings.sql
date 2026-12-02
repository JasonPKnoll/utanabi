-- How each owner reads a song's lyrics: one saved setting, shown in the song's Reading sheet and in You › Reading.
-- japanese is how the Japanese is written (furigana over the kanji, kanji only, or kana only); english is how much
-- English shows (none, each line as a sentence, or each word's under it); romaji is whether each line is in Latin
-- letters too, and romaji_style how they write a long vowel (tōkyō with macrons, or toukyou spelled kana by kana),
-- kept while romaji is off. No row means the defaults: furigana, no English, and no romaji.
CREATE TABLE reading_settings (
    owner        INTEGER NOT NULL PRIMARY KEY CHECK (owner >= 0),
    japanese     TEXT    NOT NULL CHECK (japanese IN ('furigana', 'kanji', 'kana')),
    english      TEXT    NOT NULL CHECK (english IN ('off', 'lines', 'words')),
    romaji       INTEGER NOT NULL CHECK (romaji IN (0, 1)),
    romaji_style TEXT    NOT NULL CHECK (romaji_style IN ('macrons', 'spelled'))
) STRICT;

-- An owner other than the device must be a user.
CREATE TRIGGER reading_settings_owner_insert BEFORE INSERT ON reading_settings
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: reading_settings.owner is not a user');
END;

CREATE TRIGGER reading_settings_owner_update BEFORE UPDATE OF owner ON reading_settings
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: reading_settings.owner is not a user');
END;

CREATE TRIGGER users_delete_reading_settings AFTER DELETE ON users
BEGIN
    DELETE FROM reading_settings WHERE owner = OLD.id;
END;
