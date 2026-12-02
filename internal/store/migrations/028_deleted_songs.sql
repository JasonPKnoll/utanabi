-- Deleting a song from your library happens at once, with Undo (docs/ui.md, "Undo over confirm"), so it doesn't go at
-- once: the library row is kept, hidden from everything the owner reads, with when it was deleted, and Undo clears
-- deleted_at again. Everything of the owner's that hangs off the row (favourite, last played, playlist entries,
-- recents, pinned lines, word times, offsets, the matched video, study progress) stays as it was meanwhile. The app
-- lets a deleted row go for good an hour on, at the owner's next delete, and then the triggers and cascades take what
-- belonged to it, as they always have.
ALTER TABLE library_songs ADD COLUMN deleted_at INTEGER CHECK (deleted_at IS NULL OR deleted_at > 0);

-- The rows to let go for good, found without reading the whole library.
CREATE INDEX library_songs_deleted ON library_songs (owner, deleted_at) WHERE deleted_at IS NOT NULL;
