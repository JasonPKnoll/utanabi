-- The parts of a song: its intro, verses, pre-choruses, choruses, bridge, and outro, each a run of its lines by
-- position. They're worked out from the song's stanzas when the song is first read, and again when its lines are
-- replaced, and are the song's, the same for everyone who has it. They order learning a song line by line, chorus
-- first, and head each part in the song view.
CREATE TABLE song_sections (
    song_id    INTEGER NOT NULL REFERENCES songs (id) ON DELETE CASCADE,
    -- The section's place in the song, counted from 0.
    position   INTEGER NOT NULL CHECK (position >= 0),
    kind       TEXT    NOT NULL CHECK (kind IN ('intro', 'verse', 'pre_chorus', 'chorus', 'bridge', 'outro')),
    -- Which verse it is, from 1; 0 for every other kind.
    number     INTEGER NOT NULL CHECK (number >= 0 AND (kind = 'verse' OR number = 0)),
    first_line INTEGER NOT NULL CHECK (first_line >= 0),
    last_line  INTEGER NOT NULL CHECK (last_line >= first_line),
    -- 1 when every line of it is sung in a section before it, such as a chorus the second time.
    again      INTEGER NOT NULL CHECK (again IN (0, 1)),
    PRIMARY KEY (song_id, position)
) STRICT, WITHOUT ROWID;
