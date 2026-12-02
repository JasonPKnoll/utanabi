-- Playlists: each owner's own lists of songs from their library, in the order they choose.
--
-- A playlist deleted is kept, hidden, for a while (deleted_at), so its Undo can bring it back whole; the app lets it
-- go for good later. updated_at moves on with every change to its name or songs.
CREATE TABLE playlists (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    owner      INTEGER NOT NULL CHECK (owner >= 0),
    name       TEXT    NOT NULL
        CHECK (length(name) BETWEEN 1 AND 100 AND name = trim(name) AND instr(name, char(10)) = 0),
    created_at INTEGER NOT NULL CHECK (created_at > 0),
    updated_at INTEGER NOT NULL CHECK (updated_at >= created_at),
    deleted_at INTEGER CHECK (deleted_at IS NULL OR deleted_at > 0),
    -- What a playlist's songs refer to, so a song is only ever in a playlist of its own owner's.
    UNIQUE (owner, id)
) STRICT;

CREATE INDEX playlists_by_name ON playlists (owner, name COLLATE NOCASE, id);

-- An owner other than the device must be a user.
CREATE TRIGGER playlists_owner_insert BEFORE INSERT ON playlists
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: playlists.owner is not a user');
END;

CREATE TRIGGER playlists_owner_update BEFORE UPDATE OF owner ON playlists
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: playlists.owner is not a user');
END;

CREATE TRIGGER users_delete_playlists AFTER DELETE ON users
BEGIN
    DELETE FROM playlists WHERE owner = OLD.id;
END;

-- A song in a playlist, once per playlist, at a position: the playlist plays in the order of its positions. Positions
-- leave gaps (the app spaces them 1024 apart), so a song moved or added between two others takes a number between
-- theirs, and the app numbers the playlist afresh only when there's no room. The song must be in the playlist owner's
-- own library: letting it go from there, or deleting the playlist for good, takes it from here.
CREATE TABLE playlist_songs (
    playlist_id INTEGER NOT NULL,
    owner       INTEGER NOT NULL,
    song_id     INTEGER NOT NULL,
    position    INTEGER NOT NULL CHECK (position > 0),
    added_at    INTEGER NOT NULL CHECK (added_at > 0),
    PRIMARY KEY (playlist_id, song_id),
    UNIQUE (playlist_id, position),
    FOREIGN KEY (owner, playlist_id) REFERENCES playlists (owner, id) ON DELETE CASCADE,
    FOREIGN KEY (owner, song_id) REFERENCES library_songs (owner, song_id) ON DELETE CASCADE
) STRICT;

-- For the two foreign keys' cascades: a song let go from a library, and a playlist deleted for good.
CREATE INDEX playlist_songs_by_song ON playlist_songs (owner, song_id);
CREATE INDEX playlist_songs_by_playlist ON playlist_songs (owner, playlist_id);
