-- Each owner's daily goal, in cards answered a day, and the time zone their days run in: an IANA name such as
-- Asia/Tokyo, as their device reports it. No row, or a null, means the defaults: 30 cards, and the server's own time
-- zone.
CREATE TABLE study_settings (
    owner      INTEGER NOT NULL PRIMARY KEY CHECK (owner >= 0),
    daily_goal INTEGER CHECK (daily_goal IS NULL OR daily_goal BETWEEN 1 AND 500),
    time_zone  TEXT    CHECK (time_zone IS NULL OR (length(time_zone) BETWEEN 1 AND 64 AND time_zone NOT GLOB '*[^A-Za-z0-9/_+-]*'))
) STRICT;

-- How many cards each owner answered each day (a pinned line practised counts as one), by the date in their time
-- zone when they answered, and whether that day met their goal. met is set by the answer that reaches the goal in
-- force then, and stays set, so raising the goal later doesn't undo a day already met. The streak is the run of met
-- days, worked out when read.
CREATE TABLE study_days (
    owner    INTEGER NOT NULL CHECK (owner >= 0),
    day      TEXT    NOT NULL CHECK (day GLOB '[0-9][0-9][0-9][0-9]-[01][0-9]-[0-3][0-9]'),
    answered INTEGER NOT NULL CHECK (answered >= 1),
    met      INTEGER NOT NULL CHECK (met IN (0, 1)),
    PRIMARY KEY (owner, day)
) STRICT, WITHOUT ROWID;

-- An owner other than the device must be a user.
CREATE TRIGGER study_settings_owner_insert BEFORE INSERT ON study_settings
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: study_settings.owner is not a user');
END;

CREATE TRIGGER study_settings_owner_update BEFORE UPDATE OF owner ON study_settings
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: study_settings.owner is not a user');
END;

CREATE TRIGGER study_days_owner_insert BEFORE INSERT ON study_days
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: study_days.owner is not a user');
END;

CREATE TRIGGER study_days_owner_update BEFORE UPDATE OF owner ON study_days
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: study_days.owner is not a user');
END;

CREATE TRIGGER users_delete_study_days AFTER DELETE ON users
BEGIN
    DELETE FROM study_settings WHERE owner = OLD.id;
    DELETE FROM study_days WHERE owner = OLD.id;
END;
