-- Favourites: a song you've marked with a heart, each owner's own. It lives on the owner's library row, so letting the
-- song go, or removing the user, takes the mark with it. favourited_at is when, in milliseconds; null when it isn't
-- one.
ALTER TABLE library_songs ADD COLUMN favourited_at INTEGER CHECK (favourited_at IS NULL OR favourited_at > 0);
