-- Line translations, now made by a translation model, and the settings for which model makes them.
--
-- line_translations is made again as 003 describes it. A database made before 003 was last changed has an older
-- shape of the table, with no style or origin, and nothing has written to it on any database yet, so making it again
-- loses nothing.
DROP TABLE line_translations;

CREATE TABLE line_translations (
    id         INTEGER PRIMARY KEY,
    line_id    INTEGER NOT NULL REFERENCES lyric_lines (id) ON DELETE CASCADE,
    lang       TEXT    NOT NULL CHECK (length(lang) BETWEEN 2 AND 8 AND lang NOT GLOB '*[^a-z-]*'),
    style      TEXT    NOT NULL CHECK (style IN ('literal', 'natural')),
    origin     TEXT    NOT NULL CHECK (origin IN ('user', 'ai', 'source')),
    model      TEXT    CHECK (model IS NULL OR length(model) BETWEEN 1 AND 100),
    source     TEXT    REFERENCES lyric_sources (code),
    text       TEXT    NOT NULL CHECK (length(text) BETWEEN 1 AND 1000),
    created_at INTEGER NOT NULL CHECK (created_at > 0),
    -- An AI translation always names its model, a source's always names the source, and yours names neither, so one
    -- kind can never pass for another.
    CHECK ((origin = 'ai') = (model IS NOT NULL)),
    CHECK ((origin = 'source') = (source IS NOT NULL)),
    -- One of each per line and language. When several exist the app shows yours first, then a source's, then AI.
    UNIQUE (line_id, lang, style, origin)
) STRICT;

-- Which model translates songs, for the whole app (the server's, in server mode): 'local' is the model the app
-- installs and runs on this machine; 'server' is a model server of your own that answers OpenAI-style chat requests
-- (Ollama, LM Studio, llama.cpp's server, vLLM), at url, with model. mode says how a server's model is asked: 'song'
-- sends the whole song at once and asks for a literal and a natural translation of each line, for a chat model;
-- 'line' sends one line at a time, for a translation model. No row means translation is off. A server's API key, when
-- it needs one, is kept sealed in server_secrets.
CREATE TABLE translation_settings (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    engine     TEXT    NOT NULL CHECK (engine IN ('local', 'server')),
    url        TEXT    CHECK (url IS NULL OR (length(url) BETWEEN 8 AND 500 AND (url GLOB 'http://*' OR url GLOB 'https://*'))),
    model      TEXT    CHECK (model IS NULL OR length(model) BETWEEN 1 AND 100),
    mode       TEXT    CHECK (mode IS NULL OR mode IN ('song', 'line')),
    updated_at INTEGER NOT NULL CHECK (updated_at > 0),
    -- A model server needs its address, its model, and how to ask it; the local model needs none of them.
    CHECK ((engine = 'server') = (url IS NOT NULL AND model IS NOT NULL AND mode IS NOT NULL)),
    CHECK (engine = 'server' OR (url IS NULL AND model IS NULL AND mode IS NULL))
) STRICT;
