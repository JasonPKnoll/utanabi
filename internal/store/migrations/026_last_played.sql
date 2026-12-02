-- When each owner last played or read each song of their library, and the line they were on, for the Library's
-- Recently played and the phone's Continue. Both live on the owner's library row, so they're each owner's own and go
-- with it. played_at is in milliseconds, null for a song never opened; played_line is the line's position, and only
-- a song played has one.
ALTER TABLE library_songs ADD COLUMN played_at INTEGER CHECK (played_at IS NULL OR played_at > 0);
ALTER TABLE library_songs ADD COLUMN played_line INTEGER
    CHECK (played_line IS NULL OR (played_line >= 0 AND played_at IS NOT NULL));

-- Recently played, newest first, read straight from an index, as the newest-added order is (024). A song never
-- played sorts as 0, after every one that was.
CREATE INDEX library_songs_by_played ON library_songs (owner, coalesce(played_at, 0), song_id);
