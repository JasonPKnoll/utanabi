-- Translation services with a key: DeepL, and hosted AI models (OpenAI, Anthropic Claude, Google Gemini, Groq,
-- OpenRouter, PLaMo). The list itself is the app's (internal/features/translations/services.go); a service is kept
-- here by its ID.
--
-- translation_settings is made again to take a service: engine 'service' is one of them, named in service, with its
-- model when it has models (DeepL has none). Its key, like a model server's, is kept sealed in server_secrets.
CREATE TABLE translation_settings_new (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    engine     TEXT    NOT NULL CHECK (engine IN ('local', 'server', 'service')),
    service    TEXT    CHECK (service IS NULL OR (length(service) BETWEEN 2 AND 20 AND service NOT GLOB '*[^a-z]*')),
    url        TEXT    CHECK (url IS NULL OR (length(url) BETWEEN 8 AND 500 AND (url GLOB 'http://*' OR url GLOB 'https://*'))),
    model      TEXT    CHECK (model IS NULL OR length(model) BETWEEN 1 AND 100),
    mode       TEXT    CHECK (mode IS NULL OR mode IN ('song', 'line')),
    updated_at INTEGER NOT NULL CHECK (updated_at > 0),
    -- A model server needs its address, its model, and how to ask it; nothing else has an address or a way to ask.
    CHECK ((engine = 'server') = (url IS NOT NULL)),
    CHECK ((engine = 'server') = (mode IS NOT NULL)),
    CHECK (engine <> 'server' OR model IS NOT NULL),
    -- A service is named; nothing else is.
    CHECK ((engine = 'service') = (service IS NOT NULL)),
    -- The local model is the app's own, with no model to choose.
    CHECK (engine <> 'local' OR model IS NULL)
) STRICT;

INSERT INTO translation_settings_new (id, engine, url, model, mode, updated_at)
SELECT id, engine, url, model, mode, updated_at FROM translation_settings;

DROP TABLE translation_settings;
ALTER TABLE translation_settings_new RENAME TO translation_settings;

-- Each account's own translation service, on a server: the service, its model when it has models, and the account's
-- own key for it, sealed (AES-256-GCM, internal/common/secretbox) under the server's key and for this owner alone, so
-- a sealed key moved to another owner's row doesn't open. The app never gives a key back, to anyone, admins included:
-- it only says whether there is one. When there's a row, the account's songs are translated with it in place of
-- translation_settings.
CREATE TABLE own_translation (
    owner      INTEGER PRIMARY KEY CHECK (owner >= 0),
    service    TEXT    NOT NULL CHECK (length(service) BETWEEN 2 AND 20 AND service NOT GLOB '*[^a-z]*'),
    model      TEXT    CHECK (model IS NULL OR length(model) BETWEEN 1 AND 100),
    -- The nonce, then the sealed key and its tag: at least 28 bytes.
    sealed_key BLOB    NOT NULL CHECK (length(sealed_key) BETWEEN 28 AND 4096),
    updated_at INTEGER NOT NULL CHECK (updated_at > 0)
) STRICT;

CREATE TRIGGER own_translation_owner_insert BEFORE INSERT ON own_translation
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: own_translation.owner is not a user');
END;
CREATE TRIGGER own_translation_owner_update BEFORE UPDATE OF owner ON own_translation
WHEN NEW.owner <> 0 AND NOT EXISTS (SELECT 1 FROM users WHERE id = NEW.owner)
BEGIN
    SELECT RAISE(ABORT, 'FOREIGN KEY constraint failed: own_translation.owner is not a user');
END;

-- Removing a user removes their service and its key too.
CREATE TRIGGER users_delete_own_translation AFTER DELETE ON users
BEGIN
    DELETE FROM own_translation WHERE owner = OLD.id;
END;
