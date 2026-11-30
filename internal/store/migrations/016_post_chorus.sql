-- A song's parts can include a post-chorus: the tag sung right after each chorus, which was counted as chorus before.
-- SQLite can't change a CHECK, so the table is made again. Its rows aren't copied: parts are worked out from a song's
-- lines, and each song works its out again the next time it's read, now with pre-choruses and post-choruses kept
-- apart from the chorus.
DROP TABLE song_sections;

CREATE TABLE song_sections (
    song_id    INTEGER NOT NULL REFERENCES songs (id) ON DELETE CASCADE,
    -- The section's place in the song, counted from 0.
    position   INTEGER NOT NULL CHECK (position >= 0),
    kind       TEXT    NOT NULL CHECK (
        kind IN ('intro', 'verse', 'pre_chorus', 'chorus', 'post_chorus', 'bridge', 'outro')
    ),
    -- Which verse it is, from 1; 0 for every other kind.
    number     INTEGER NOT NULL CHECK (number >= 0 AND (kind = 'verse' OR number = 0)),
    first_line INTEGER NOT NULL CHECK (first_line >= 0),
    last_line  INTEGER NOT NULL CHECK (last_line >= first_line),
    -- 1 when every line of it is sung in a section before it, such as a chorus the second time.
    again      INTEGER NOT NULL CHECK (again IN (0, 1)),
    PRIMARY KEY (song_id, position)
) STRICT, WITHOUT ROWID;
