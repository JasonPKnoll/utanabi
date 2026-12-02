-- What each owner searched for and opened lately, for the search palette and the phone's search screen: a short list
-- of each, newest first. The app keeps the newest few and lets the rest go as it adds one.
--
-- A search is kept once per owner, by its text as searched (normalized, its spaces collapsed); searching it again
-- moves it to the top. used_at is when, in milliseconds, and only goes up within an owner, so the order is never a tie.
CREATE TABLE recent_searches (
    owner   INTEGER NOT NULL CHECK (owner >= 0),
    query   TEXT    NOT NULL CHECK (length(query) BETWEEN 1 AND 200 AND query = trim(query)),
    used_at INTEGER NOT NULL CHECK (used_at > 0),
    PRIMARY KEY (owner, query)
) STRICT;

CREATE INDEX recent_searches_by_time ON recent_searches (owner, used_at);

-- An owner other than the device must be a user.
CREATE TRIGGER recent_searches_owner_insert BEFORE INSERT ON recent_searches
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: recent_searches.owner is not a user');
END;

CREATE TRIGGER recent_searches_owner_update BEFORE UPDATE OF owner ON recent_searches
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: recent_searches.owner is not a user');
END;

CREATE TRIGGER users_delete_recent_searches AFTER DELETE ON users
BEGIN
    DELETE FROM recent_searches WHERE owner = OLD.id;
END;

-- A song opened lately, only ever one in the owner's library: letting it go from the library, or removing the user,
-- takes it from here too.
CREATE TABLE recent_songs (
    owner     INTEGER NOT NULL,
    song_id   INTEGER NOT NULL,
    opened_at INTEGER NOT NULL CHECK (opened_at > 0),
    PRIMARY KEY (owner, song_id),
    FOREIGN KEY (owner, song_id) REFERENCES library_songs (owner, song_id) ON DELETE CASCADE
) STRICT;

CREATE INDEX recent_songs_by_time ON recent_songs (owner, opened_at);
