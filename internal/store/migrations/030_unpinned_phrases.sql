-- Unpinning a line happens at once, with Undo (docs/ui.md, "Undo over confirm"), so it doesn't go at once: the pin is
-- kept, hidden from everything the owner reads, with when it was unpinned, and Undo clears unpinned_at again, so the
-- pin comes back with its note and progress. Pinning the same place again brings it back the same way. The app lets
-- an unpinned pin go for good an hour on, at the owner's next unpin.
ALTER TABLE pinned_phrases ADD COLUMN unpinned_at INTEGER CHECK (unpinned_at IS NULL OR unpinned_at > 0);

-- The pins to let go for good, found without reading them all.
CREATE INDEX pinned_phrases_unpinned ON pinned_phrases (owner, unpinned_at) WHERE unpinned_at IS NOT NULL;
