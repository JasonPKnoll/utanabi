-- Suspended accounts. An admin can suspend an account from the Admin page: it can't sign in, and its sessions end. Its
-- songs, progress, and keys are kept, so restoring it gives it back as it was. Admins themselves can't be suspended
-- from the app: who's an admin is set only with the admin command, on the server's machine.
ALTER TABLE users ADD COLUMN suspended_at INTEGER CHECK (suspended_at IS NULL OR suspended_at > 0);
