-- An account on the beta sees the features still being made (internal/beta). Like being an admin, it's set only from
-- the server's own machine, with the admin command, never from the app.
ALTER TABLE users ADD COLUMN beta INTEGER NOT NULL DEFAULT 0 CHECK (beta IN (0, 1));
