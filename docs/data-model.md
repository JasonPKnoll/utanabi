# Data model

How Utanabi stores songs, lyrics, words, meanings, grammar, conjugation, and flashcards. This is the plan the migrations follow. Each table arrives with the issue that first needs it.

## Three levels of a song

| Level | Table | What it is | Used for |
| --- | --- | --- | --- |
| **Line** | `lyric_lines` | One sung line: 君の声を探している | Building and showing the song. The example sentence on a card. |
| **Word** | `line_words` | One learnable unit: 探している, as the word 探す in the 〜ている form | Tapping, looking up, explaining, saving to a card. |
| **Token** | `line_tokens` | One piece from the tokenizer: 探し, て, いる | Furigana, and nothing else. |

A line is the sentence unit for songs and cards. A lyric line isn't always a grammatical sentence, but it's how songs are sung and read, and a card can show the line before and after it for context.

Words and tokens are different because a tokenizer cuts finer than a learner thinks. 探している comes out as three tokens, but it's one word to learn: 探す (to search), conjugated into 〜ている (is doing).

## The rules

1. **Store each fact once, at its source. Compute everything you can derive.**
    - **The line text is stored exactly as sung,** conjugations and all.
    - **Readings are stored** per token, because tokenizers guess wrong on lyrics (運命 sung as さだめ).
    - **Each word's analysis is stored:** its dictionary form, which meaning it has here, what grammar it carries, and its conjugation steps. A tokenizer guesses these, and the user can correct them.
    - **Romaji is never stored.** It comes from the readings.
    - **Furigana is never stored as markup.** It comes from each token's surface and reading.
    - **Conjugation tables are never stored.** Every form of 探す is computed in Go from the dictionary form and the verb class.
    - **Example sentences for a card are never stored.** They're found with a query: every line where that word, with that meaning, appears.
2. **The database refuses bad data.** Every table is `STRICT`. Foreign keys, `CHECK` limits, `UNIQUE` rules, and partial unique indexes back up the checks in Go.
3. **Text is normalized before it is saved.** Unicode NFC everywhere. Half-width katakana becomes full-width. Readings are hiragana only.
4. **Every row from an outside source says where it came from,** so community lyrics can be refreshed, or removed if a source is switched off (#7).
5. **Times are UTC, in integer milliseconds.**
6. **Your data and reference data live in different files.** `utanabi.db` holds your songs, analyses, and cards, and changes only through migrations. `dictionary.db` holds the dictionary and the grammar list. It's read-only, and an app update replaces it whole. Rows in `utanabi.db` refer to it by IDs that never change: the JMdict entry number, and grammar point IDs that are never renamed or reused.
7. **Every analysis says who made it:** `auto` (the tokenizer) or `user` (you corrected it). Running a better tokenizer later never overwrites a `user` analysis.
8. **Rules that span rows are triggers.** A word must end on a token that exists, words in a line must not overlap, and conjugation steps must count up from 0 with no gaps. Triggers in the migration refuse anything else.
9. **IDs that others point at are never reused.** `songs`, `lyric_lines`, `line_words`, and `cards` use `AUTOINCREMENT`, so an old link or reference can't land on a different row.

The schema is in `internal/store/migrations/002_songs.sql`, `003_learning.sql`, and `004_token_pos.sql`. `internal/store/schema_integration_test.go` proves each rule: it fills in one fully analysed line, then checks that each kind of bad row is refused for the right reason, and that deleting a song removes everything learned from it.

## Your data: `utanabi.db`

```mermaid
erDiagram
    lyric_sources ||--o{ songs : provides
    songs ||--o{ lyric_lines : has
    lyric_lines ||--o{ line_tokens : "split into"
    lyric_lines ||--o{ line_words : "made of"
    line_words ||--o{ word_inflections : "conjugated by"
    lyric_lines ||--o{ line_translations : "translated as"
    lyric_lines |o--o{ cards : "saved from"
```

### `lyric_sources`

| Column | Type | Rules |
| --- | --- | --- |
| `code` | TEXT, primary key | `user`, `lrclib`, `netease`, `qqmusic`. A table, not a `CHECK` list, so a new source is one `INSERT`. |
| `name` | TEXT | Shown in the app: "Your lyrics", "LRCLIB". |

### `songs`

| Column | Type | Rules |
| --- | --- | --- |
| `id` | INTEGER, primary key, `AUTOINCREMENT` | Never reused. |
| `title` | TEXT | 1 to 200 characters. |
| `title_reading` | TEXT, nullable | Kana, for sorting. |
| `artist` | TEXT | 0 to 200 characters. |
| `duration_ms` | INTEGER, nullable | Above 0. Used to match songs at a source. |
| `source` | TEXT, references `lyric_sources` | |
| `source_ref` | TEXT, nullable | The source's own ID. Null exactly when `source` is `user`. `UNIQUE (source, source_ref)`. |
| `from_romaji` | INTEGER, 0 or 1 | 1 when the lyrics came in romaji only and the app wrote them in Japanese as the song was added (022): the kanji are its best guess, and the song view says so. |
| `created_at`, `updated_at` | INTEGER | |

### `lyric_lines`

| Column | Type | Rules |
| --- | --- | --- |
| `song_id` | INTEGER, references `songs`, cascade | |
| `position` | INTEGER | 0, 1, 2 within the song. `UNIQUE (song_id, position)`. |
| `stanza` | INTEGER | Goes up by one at each verse break. Blank lines aren't stored. |
| `text` | TEXT | The line as sung, NFC. 1 to 500 characters. |
| `start_ms` | INTEGER, nullable | From synced lyrics. |

### `song_sections`

The song's parts: intro, verses, pre-choruses, choruses, bridge, and outro, each a run of lines. They're the song's, the same for everyone who has it, and are worked out in Go (`findSections`, `internal/features/songs/sections.go`) from the stanzas and the lines that repeat, the first time the song is read, and again after its lines are replaced.

| Column | Type | Rules |
| --- | --- | --- |
| `song_id` | INTEGER, references `songs`, cascade | |
| `position` | INTEGER | The part's place in the song, from 0. Primary key with `song_id`. |
| `kind` | TEXT | `intro`, `verse`, `pre_chorus`, `chorus`, `post_chorus`, `bridge`, or `outro`. |
| `number` | INTEGER | Which verse, from 1; 0 for every other kind. |
| `first_line`, `last_line` | INTEGER | Its lines, by `lyric_lines.position`, both included. |
| `again` | INTEGER, 0 or 1 | 1 when every line of it was sung in an earlier part, such as the chorus the second time. |

How a part's kind is found:
- **Chorus:** a stanza with half or more of its lines sung in other stanzas, or one that opens with a hook: a line that opens a chorus, or opens two or more stanzas. Choruses next to each other are one chorus, less what repeats around it: stanzas sung alike (the same opening line, or half their lines) are grouped, and the group sung the most, in lines, is the chorus.
- **Verse:** the stanzas between choruses, numbered. A song with no chorus is a verse per stanza.
- **Pre-chorus:** the last stanza before a chorus, when some of its lines repeat, and the repeated stanzas a run of chorus starts with before the chorus itself.
- **Post-chorus:** the repeated stanzas a run of chorus ends with after the chorus itself, such as a tag sung after every chorus.
- **Bridge:** a part after two or more choruses and before the last, shorter than the average verse.
- **Intro:** a first stanza of one or two lines that aren't sung again. **Outro:** whatever follows the last chorus.

### `line_tokens`

Only what furigana and romaji need. The tokenizer (kagome, in `internal/common/morph`) fills it when a song is saved, in the same transaction. A song saved before that gets its tokens the first time it's opened.

| Column | Type | Rules |
| --- | --- | --- |
| `line_id` | INTEGER, references `lyric_lines`, cascade | |
| `position` | INTEGER | `UNIQUE (line_id, position)`. |
| `surface` | TEXT | Exactly as written in the line. |
| `reading` | TEXT, nullable | Hiragana. Null for punctuation, Latin text, and numbers. |
| `reading_source` | TEXT | `auto` or `user`. |
| `pos` | TEXT, nullable | The part of speech, a coarse code: `noun`, `pronoun`, `verb`, `adjective`, `adverb`, `particle`, `auxiliary`, `prefix`, `suffix`, `conjunction`, `interjection`, `symbol`, or `other`. Romaji needs it to read は, へ, and を as wa, e, and o when they are particles, and to know which tokens join the word before them. Null when it isn't known. Added in 004. |

**Always true:** a line's token surfaces, in order, join back into exactly its `text`. The app checks this before saving; a line whose tokens don't fit is saved without tokens, and shows without furigana, instead of failing the song.

### `line_words`

The learnable units of a line. Each covers a run of tokens.

| Column | Type | Rules |
| --- | --- | --- |
| `line_id` | INTEGER, references `lyric_lines`, cascade | |
| `first_token`, `last_token` | INTEGER | The token positions it covers. `first_token <= last_token`. `UNIQUE (line_id, first_token)`. |
| `kind` | TEXT | `content` (noun, verb, adjective, adverb), `particle`, `expression` (a set phrase), or `auxiliary` (a grammar word that stands alone, like だ or です). |
| `lemma` | TEXT | The dictionary form: 探す for 探している, 美しい for 美しかった. |
| `lemma_reading` | TEXT, nullable | Hiragana: さがす. Null for words in Latin letters, such as "love" in a J-pop line. |
| `conj_class` | TEXT, nullable | How the word conjugates, a JMdict code: `v5s` (godan, す), `v1` (ichidan), `vs-i` (する), `vk` (来る), `v5k-s` (行く), `adj-i`, `adj-ix` (いい), `adj-na`, and so on. Null for words that don't conjugate. The database checks the code's shape; Go checks it against the full list, so a new code needs no table rebuild. |
| `entry_id` | INTEGER, nullable | The JMdict entry. Null for particles and words the dictionary doesn't have. |
| `sense_index` | INTEGER, nullable | **Which meaning applies in this line.** 光る means "to shine", but also "to stand out". Set only with `entry_id`. |
| `grammar_point_id` | TEXT, nullable | **What a particle or expression does here,** for example `ni-place` for に in 空に. |
| `analysis_source` | TEXT | `auto` or `user`. |

`CHECK` rules: a `particle` has a `grammar_point_id`. A `sense_index` needs an `entry_id`.

**Always true:**
- The words of a line don't overlap.
- Every token that isn't punctuation belongs to exactly one word.

How the songs slice fills it is under "Finding words" below.

### `sung_readings`

The reading a song's lyrics give a word in place of its dictionary one. This is gikun (義訓), a way of writing lyrics: the lyricist writes a word in kanji chosen for its meaning and gives it a reading of their own, printed as furigana over it in the official lyrics, such as 羅針盤 ("compass") read コンパス, or 地球 read ほし. Plain-text lyrics, such as LRCLIB's, drop that furigana, so you add it back, in the word sheet. Each owner's own, since a song from a lyrics source is shared: your reading never changes the song for anyone else.

| Column | Type | Rules |
| --- | --- | --- |
| `owner` | INTEGER | Whose reading it is (see "Accounts and owners"). |
| `line_id` | INTEGER, references `lyric_lines`, cascade | |
| `first_token`, `last_token` | INTEGER | The word's tokens. `first_token <= last_token`. Primary key `(owner, line_id, first_token)`. |
| `surface` | TEXT | The word as written. The reading is used only while the line's tokens there still spell it, so a line analysed again never puts it over another word. |
| `reading` | TEXT | Hiragana or katakana, as it should show over the word, with ー and the iteration marks. 1 to 100 characters. |

It changes what's sung, not what the word is: the word's furigana, its romaji, and the word sheet's "Sung as" follow it, while its dictionary form and reading, its meaning, and its card stay the written word's. A katakana reading goes over the whole word; a hiragana one is lined up with the word's kana, like any furigana.

### `word_times`

When the words of a line are sung. Lyrics sources give a time per line only, so without these the sweep across a line spreads its words by their beats, a guess that misses by about half a second on average. Each row is the time one word starts, by the character of the line's text it starts at. They come from the AMLL TTML DB, a CC0 database of songs timed word by word by hand (source `amll`), looked up when a synced song is added from LRCLIB or when you press Find word times, or from tapping along with the song (source `user`). Each owner's own, as offsets and sung readings are, since the song is shared.

| Column | Type | Rules |
| --- | --- | --- |
| `owner` | INTEGER | Whose timing it is (see "Accounts and owners"). |
| `line_id` | INTEGER, references `lyric_lines`, cascade | |
| `at` | INTEGER | The character of the line's text the word starts at, in Unicode code points, 0 to 499. Primary key `(owner, line_id, at)`. Characters, not tokens or pieces, so a line analysed again keeps its timing. |
| `start_ms` | INTEGER | When the word starts, in the lyrics' own time, before the owner's offset onto the track. 0 to an hour. |
| `source` | TEXT | `amll` or `user`. A line's times are all from one source: setting a line replaces all of its times, and found times never replace a line you tapped. |

A database sheet is timed for its own recording, so its times are moved onto the lyrics' by the middle difference between the two's line starts, over the lines whose letters and digits match exactly. A sheet is used only when it matches at least 6 lines, and 60% of the song's.

### `word_inflections`

How a word got from its dictionary form to the form in the line. The steps are ordered, because Japanese stacks conjugations.

| Column | Type | Rules |
| --- | --- | --- |
| `word_id` | INTEGER, references `line_words`, cascade | |
| `step` | INTEGER | 0, 1, 2 in the order they apply. Primary key `(word_id, step)`. |
| `grammar_point_id` | TEXT | A `conjugation` grammar point: `te-form`, `teiru`, `past`, `negative`, `polite-masu`, `potential`, `passive`, `causative`, `volitional`, `conditional-ba`, `conditional-tara`, `imperative`, and the rest of the list. |

Examples:

| As sung | Dictionary form | Steps |
| --- | --- | --- |
| 探している | 探す (`v5s`) | `te-form`, `teiru` |
| 光った | 光る (`v5r`) | `past` |
| 美しかった | 美しい (`adj-i`) | `past` |
| 行こう | 行く (`v5k-s`) | `volitional` |
| 会えない | 会う (`v5u`) | `potential`, `negative` |
| 食べさせられなかった | 食べる (`v1`) | `causative`, `passive`, `negative`, `past` |
| 待ってる | 待つ (`v5t`) | `te-form`, `teru` (spoken short form of `teiru`) |
| 消えぬ | 消える (`v1`) | `nu` (old negative, common in songs) |

An unconjugated word has no rows here.

Indexed by grammar point (migration 033), so the grammar guide finds a conjugation's words without reading every step.

### `line_translations`

A translation of a line, written as a sentence. There are three kinds of English for a line, and the database keeps them apart:

| Kind | Example for 夜の空に星が光る | Where it lives |
| --- | --- | --- |
| **Word-by-word gloss** | 夜 night · の 's · 空 sky · に in · 星 star · が (subject) · 光る shine | **Never stored.** Computed from `line_words` and the dictionary, so it always matches the analysis. |
| **Literal translation** | Night's sky in, the stars shine | A row with `style = 'literal'`: a sentence that follows the Japanese words and order. |
| **Natural translation** | Stars shine in the night sky | A row with `style = 'natural'`: fluent English. |

Each row also says who wrote it, so an AI translation can never pass for yours:

| Column | Type | Rules |
| --- | --- | --- |
| `line_id` | INTEGER, references `lyric_lines`, cascade | |
| `lang` | TEXT | `en` for now. |
| `style` | TEXT | `literal` or `natural`. |
| `origin` | TEXT | `user` (you), `ai` (a language model), or `source` (a lyrics source, such as NetEase, which has translated lyrics). |
| `model` | TEXT, nullable | The AI model that wrote it. Set exactly when `origin` is `ai`, so it can be traced and redone with a better model. |
| `source` | TEXT, nullable, references `lyric_sources` | The lyrics source it came from. Set exactly when `origin` is `source`. |
| `text` | TEXT | 1 to 1000 characters. |
| `created_at` | INTEGER | UTC milliseconds. |

`UNIQUE (line_id, lang, style, origin)`: one of each per line and language. A line can have your natural translation, an AI literal one, and an AI natural one side by side. When more than one of the same style exists, the app shows yours first, then a source's, then the AI's, and labels which it is.

Translation models fill these rows (`internal/features/translations`): a song is translated once, the first time it's read with the English aid on, and every row is `origin = 'ai'` with the model's name in `model`. A model that gives one translation of a line (the local one does) fills only `natural`; a chat model asked for the whole song fills both. Translating again replaces a line's AI rows. The rows belong to the song's lines, so everyone who has the song reads the same English.

### `translation_settings`

Which model translates, for the whole app (on a server, for everyone without a service of their own, changed only by an admin). No row means translation is off. Made again in 020 to take a service.

| Column | Type | Rules |
| --- | --- | --- |
| `id` | INTEGER | Always 1: one row at most. |
| `engine` | TEXT | `local`, the model the app installs and runs on this machine; `server`, a model server of your own; or `service`, a translation service with a key. |
| `service` | TEXT, nullable | For `service` only: the service's ID from `services.go` (`deepl`, `openai`, `anthropic`, `gemini`, `groq`, `openrouter`, `plamo`), lowercase letters. |
| `url`, `mode` | TEXT, nullable | For `server` only, and then both: its address up to `/v1` (http or https), and `song` (the whole song in one request, for a chat model) or `line` (a line at a time, for a translation model). |
| `model` | TEXT, nullable | The model's name: always for `server`, for a `service` that has models (DeepL has none), never for `local`. |
| `updated_at` | INTEGER | UTC milliseconds. |

A model server's or a service's API key is kept sealed in `server_secrets` as `translation_api_key`. The local model itself is files in the data folder's `translation` folder, not rows: llama.cpp's server program and the LFM2 model, written only after each passes its pinned SHA-256.

### `own_translation`

Each account's own translation service, on a server (added in 020): when there's a row, the account's songs are translated with it in place of `translation_settings`.

| Column | Type | Rules |
| --- | --- | --- |
| `owner` | INTEGER | Primary key: one service per owner. A user (or 0, the device), checked by trigger; removing the user removes the row. |
| `service` | TEXT | The service's ID from `services.go`, lowercase letters. |
| `model` | TEXT, nullable | The model's name, for a service that has models. |
| `sealed_key` | BLOB | The owner's own key for the service, sealed under the server's key and tied to `own_translation_key_<owner>`, so it opens only in that owner's row. Never given back by the app, to anyone. |
| `updated_at` | INTEGER | UTC milliseconds. |

### `cards`

Your flashcards. Three kinds.

| Column | Type | Rules |
| --- | --- | --- |
| `id` | INTEGER, primary key | |
| `kind` | TEXT | `word`, `grammar`, or `line`. |
| `entry_id`, `sense_index` | INTEGER, nullable | A `word` card: one meaning of one dictionary word. |
| `grammar_point_id` | TEXT, nullable | A `grammar` card: one use of a particle, one conjugation, or one pattern. |
| `line_id` | INTEGER, nullable, references `lyric_lines`, cascade | A `line` card's line. The card goes when the line goes. |
| `context_line_id` | INTEGER, nullable, references `lyric_lines`, `ON DELETE SET NULL` | The line a `word` or `grammar` card was saved from. The card stays when the line goes. |
| `label`, `label_reading` | TEXT | A copy of the word or pattern as saved (光る, ひかる), so the card reads correctly if the dictionary changes or the song is deleted. |
| `created_at` | INTEGER | |

`CHECK` rules give each kind exactly the columns it needs. Partial unique indexes keep one card per target:
- one `word` card per `(entry_id, sense_index)`
- one `grammar` card per `grammar_point_id`
- one `line` card per `line_id`

**A word in five songs is one card** with five example lines, found by a query on `line_words`.

**Learning a song line by line** (`SongPath`, `internal/features/study/path.go`) makes a `line` card for each step: one line, or a short line joined with the next (a kanji counts as two characters, and four or fewer is short: ない ない, Yeah). A step's card is on its first line, labelled with the step's text. The steps run chorus first, then the other parts in order; a line sung again is learned once, where it's first met, and so is each word. A step is learned when its line card and every word card first met in it are.

What a card shows:

| Kind | Front | Back |
| --- | --- | --- |
| `word` | 光る, highlighted in a line from your songs | Reading and romaji, the meaning used in the song, the other meanings, and its conjugation class |
| `grammar` | The line, with に or 〜ている highlighted | What it does ("place: where something happens"), with the rule for forming it |
| `line` | 夜の空に星が光る, with furigana | Its romaji and word-by-word gloss; with translations, the natural and literal English too, each labelled with who wrote it |

### `card_progress`

How far you've got with each card, one row per card once it's been answered. Review is a simple loop, set out in [design](design.md#study): a right answer adds one to `streak`, a wrong one puts it back to 0, and a card counts as learned while its streak is at least the `study_streak` setting (3 by default). Learned is worked out when read, not stored, so changing the setting applies at once. So is when a learned card is next due for review (`schedule` in `internal/features/study/review.go`), from its streak and `reviewed_at`: a day after it's learned, then 3 days, a week, 2 weeks, a month, and 3 months, each right answer moving it a gap further. A wrong answer ends the streak, and the card is learned again.

| Column | Type | Rules |
| --- | --- | --- |
| `card_id` | INTEGER, primary key, references `cards`, cascade | The row goes when its card goes. |
| `streak` | INTEGER | Right answers in a row now, 0 or more, and never more than `right_count`. |
| `right_count`, `wrong_count` | INTEGER | Every answer so far. |
| `reviewed_at` | INTEGER | The last answer. |

**Studying a song** makes a `word` card for each word meaning in it that doesn't have one (from `line_words` with an entry and sense, `context_line_id` the first line it's sung in), so a word in five songs is still one card, and its progress carries from song to song.

**Your words** (Learn › Words, `WordPage` in `internal/features/study/words.go`) aren't stored: each read works them out from every word meaning sung in a song of your library, with its card and progress if it has them, plus every word you've answered whose songs have since left the library. A word is new until its card is first answered, learning while its streak is under the goal, then learned; due is learning, or learned with its review time come. Its label and part of speech come from its card, else the first line word of it in your library ([decision 0029](decisions/0029-words-list-worked-out-from-the-library.md)).

### `study_settings` and `study_days`

Your daily goal and streak (031, `internal/features/study/daily.go`, [decision 0030](decisions/0030-daily-goal-and-streak-by-the-devices-day.md)). `study_settings` is one row per owner: `daily_goal`, the cards a day you mean to answer (1 to 500, null for the default, 30), and `time_zone`, the IANA name your device reports (null for the server's own), which decides when your day starts. `study_days` is one row per owner and day you answered on: `day` (YYYY-MM-DD in your zone at the time), `answered`, the cards answered that day (a pinned line practised counts as one), and `met`, set by the answer that reaches the goal in force then and kept, so raising the goal later doesn't undo the day. Since 032, `learned` counts the word cards whose answer that day brought their streak up to the goal that learns a card (a card learned again after a wrong answer counts again; line cards and pinned lines don't), which Learn › Today adds up by week ([decision 0032](decisions/0032-todays-review-across-songs.md)); days before it count none. Both go with their owner's account.

Your streak isn't stored: it's the run of met days that reaches today (once today's cards reach the goal) or yesterday, worked out when read, and so is the longest run.

### `pinned_phrases`

A run of a song's lyrics you pinned to practise: part of a line, a whole line, or a sentence across up to four. Added in 018 (`internal/features/study/phrases.go`). It isn't a card, because a phrase belongs to one song and holds its own run of characters, so it keeps its progress in its own columns, scheduled as cards are.

| Column | Type | Rules |
| --- | --- | --- |
| `owner` | INTEGER | Whose pin it is; triggers check it's a user or the device. |
| `song_id` | INTEGER, references `songs`, cascade | The song it's from. A song let go from the owner's library takes its pins (a trigger), and removing a user takes theirs. |
| `first_line`, `last_line` | INTEGER | The positions of its first and last lines, at most four lines. Positions, not line IDs, so a pin outlives the song being built again. |
| `first_char`, `end_char` | INTEGER | Where it starts in the first line and stops (not included) in the last, in characters. The app widens a run to whole tokens before saving, so a pin never cuts a word in two. |
| `text` | TEXT, 1 to 1000 | A copy of what it held when pinned, each line's part joined by " / ". While the song's lines still hold this text, the phrase is shown from them, with furigana and its words; when they don't, as its text alone. |
| `note` | TEXT, 1 to 500, or null | What it means to you, in your words. |
| `streak`, `right_count`, `wrong_count`, `reviewed_at` | INTEGER | Progress, as `card_progress` keeps it; `reviewed_at` is set exactly when there's been an answer. |
| `unpinned_at` | INTEGER, or null | When it was unpinned (030). An unpinned pin is hidden from every read and kept an hour, so Undo (`Repin`) brings it back with its note and progress; the owner's next unpin after that lets it go ([decision 0028](decisions/0028-unpin-a-line-with-undo-by-hiding-its-pin.md)). |

One pin per owner and run (`UNIQUE`); pinning the same run again keeps it, with a new note if one's given, and brings it back if it was unpinned.

### Recent searches and songs

What each owner searched for and opened lately, for the desktop's search palette and the phone's search screen
(`internal/features/recents`). Added in 023. Each keeps the newest 20 per owner: adding one lets the oldest past that
go. Their times only go up within an owner (a new one is at least one millisecond after the newest), so the newest is
always first.

| Table | What it holds |
| --- | --- |
| `recent_searches` | `owner` (triggers check it's a user or the device; removing a user takes theirs), `query` (1 to 200 characters, normalized with `jtext.Normalize` and its spaces collapsed, so trimmed; primary key with `owner`, so searching again moves it to the top), and `used_at`. A link searched for isn't kept. |
| `recent_songs` | `owner`, `song_id`, and `opened_at`, the last time the song view opened it. `(owner, song_id)` references `library_songs` (cascade), so it's only ever a song in the owner's library, and letting the song go, or removing the user, takes it from here too. |

### Reading settings

How each owner reads a song's lyrics, one saved setting that the song's Reading sheet and You › Reading (Settings ›
Reading on the desktop) both show and change (`internal/features/reading`; record
[0027](decisions/0027-reading-settings-on-the-server.md)). Added in 029. No row means the defaults: furigana, no
English, and romaji off, so every new account starts with romaji off.

| Column | Type | What it holds |
| --- | --- | --- |
| `owner` | INTEGER, primary key | A user or the device (triggers check; removing a user takes theirs). |
| `japanese` | TEXT | How the Japanese is written: `furigana`, `kanji` (kanji only), or `kana` (kana only). |
| `english` | TEXT | How much English shows: `off`, `lines` (each line as a sentence), or `words` (each word's English under it). |
| `romaji` | INTEGER, 0 or 1 | Whether each line shows in Latin letters too. |
| `romaji_style` | TEXT | How romaji writes a long vowel: `macrons` (tōkyō) or `spelled` (toukyou). Kept while romaji is off. |

Before 029 these lived only on each device, as six switches in `localStorage` (`utanabi.readingAids`). The first time
an account with nothing saved opens the app on a device that has them, the app carries them over (`fromAids` in
`frontend/src/lib/reading.svelte.ts`: kana wins over furigana, word by word over lines) and saves them, then forgets the
device's copy.

### Playlists

Each owner's own lists of songs from their library, in the order they choose (`internal/features/songs`,
`playlists.go`; record [0025](decisions/0025-playlists-in-the-songs-slice.md)). Added in 027.

| Table | What it holds |
| --- | --- |
| `playlists` | `id`, `owner` (triggers check it's a user or the device; removing a user takes theirs), `name` (1 to 100 characters, trimmed, on one line; two playlists may share one), `created_at`, `updated_at` (moves on with every change to its name or songs, never before `created_at`), and `deleted_at`: a playlist deleted is kept, hidden from every read and change, so Undo can bring it back whole, and let go for good an hour on, at its owner's next delete. `UNIQUE (owner, id)` is what its songs refer to. |
| `playlist_songs` | `playlist_id`, `owner`, `song_id`, `position`, and `added_at`. `(owner, playlist_id)` references `playlists` and `(owner, song_id)` references `library_songs`, both cascading, so a playlist only ever holds songs of its owner's own library, and letting a song go, or deleting the playlist for good, takes it from here. A song is in a playlist once (`PRIMARY KEY (playlist_id, song_id)`). The playlist plays in the order of `position` (above 0, `UNIQUE` within the playlist): positions are spaced 1024 apart, a song moved or added between two takes a number in the gap, and the app numbers the playlist afresh, in one transaction, only when a gap runs out. |

### Spotify

Only in server mode, with `UTANABI_SPOTIFY_CLIENT_ID` set (`internal/features/spotify`). Added in 009.

| Table | What it holds |
| --- | --- |
| `spotify_links` | One per owner who connected Spotify: `owner` (primary key), `access_token`, `refresh_token`, `expires_at`, `display_name`, `connected_at`, and `scopes` (the permissions Spotify gave, space-separated, from 011; the page can play a song itself only with `streaming`, so a connection made before has to be made again). The tokens are Spotify's, to call its API for the owner, and never leave the server. Removing a user removes theirs. |
| `spotify_tracks` | The Spotify track each song is: `song_id` (primary key, cascade), `track_id` (22 letters and digits), and `duration_ms` (the track's length, from 010; empty for a track matched before it, until it plays), found once by the song's title, artist, and length, and shared, like the song. |
| `lyric_offsets` | How far an owner has shifted a song's lyrics to line up with its track: `owner`, `song_id` (cascade), and `offset_ms`, within a minute either way; a line timed at t is sung at t + `offset_ms`. Each owner's own, since the song is shared. Without one, the lyrics play as timed, and when they're timed for a length more than a second off the track's, the bar suggests setting the timing. The app doesn't guess the offset from the lengths: a difference in length doesn't say where in the song it is (Shinunoga E-Wa's lyrics are 5.4 seconds longer than its track, yet start only 0.9 seconds late). Added in 010. |
| `youtube_videos` | Each owner's YouTube video for a song: `owner`, `song_id` (cascade; primary key with `owner`), `video_id` (YouTube's 11 characters), `title`, `channel`, `duration_ms` (empty for a pasted video with no search to read it), `offset_ms` (within a minute either way, as for `lyric_offsets`), `chosen` (1 when pasted, 0 when search found it), and `matched_at`. Each owner's own, since the song is shared. Removing a user removes theirs. Added in 012. |
| `server_secrets` | Secrets the server keeps for everyone, each sealed under the server's own key (`secret.key` in the data folder, never in the database): `name` (primary key, such as `youtube_api_key`), `sealed` (the nonce, then the sealed value and its tag), and `updated_at`. Not scoped to an owner, since they're the server's; only admins and the admin command change them. Added in 013. |

### Accounts and owners

Server mode has accounts, signed in with passkeys (see [security](security.md#identity)). Everything that is one person's has an **owner**: a user's ID, or `0` for the device. The desktop and phone apps have no accounts, so everything they save is the device's, and so is whatever a server saved before it had accounts. SQLite can't add a foreign key with `ALTER TABLE`, and `0` is no user, so triggers check that any other owner is a user, and removing a user removes everything that was theirs.

| Table | What it holds |
| --- | --- |
| `users` | `id`, `handle` (32 random bytes, the user handle passkeys are made for, never shown), `name` (3 to 32 of `a-z 0-9 _ -`, unique), `created_at`, `admin` (0 or 1, set only by the admin command), `beta` (0 or 1, from 019, set by the admin command or on the Admin page: the account sees the features still being made, `internal/beta`), and `suspended_at` (from 021: when an admin suspended the account, which then can't sign in; null when it isn't). |
| `invites` | An invite that makes one account: `code_hash` (SHA-256 of the code, never the code), `created_by`, `created_at`, `expires_at` (a week on), and `used_by` and `used_at` once it's used. A used invite stays as the record of who joined with it; an unused one can be revoked (deleted). |
| `passkeys` | One per passkey: `id` (the credential ID), `user_id` (cascade), `public_key`, `attestation_type`, `transports` (JSON list), `aaguid`, `sign_count`, `backup_eligible`, `backup_state`, `created_at`, `last_used_at`. Never a private key. |
| `sessions` | `token_hash` (SHA-256 of the cookie's token, never the token), `user_id` (cascade), `created_at`, `expires_at`. |
| `library_songs` | Each owner's library: `(owner, song_id)` with `added_at`. A song from a lyrics source is saved once however many people add it, so its analysis is shared; a song with your own lyrics is only in its owner's library. A trigger deletes a song when the last library holding it lets it go. `library_songs_by_added` (024) on `(owner, added_at, song_id)` reads the songs list's default order, newest first, straight from the index. `favourited_at` (025) is when the owner marked the song as a favourite, or null: a favourite is each owner's own, and goes with the library row. `played_at` and `played_line` (026) are when the owner last played or opened the song, and the position of the line they were on (null for a song never opened; only a song played has a line); `library_songs_by_played` on `(owner, coalesce(played_at, 0), song_id)` reads Recently played straight from the index. `deleted_at` (028) is when the owner deleted the song, or null: a deleted song is kept, hidden from every read of the owner's, so Undo brings it back with everything of theirs that hangs off the row, and goes for good an hour on, at their next delete, when the triggers and cascades take what belonged to it ([decision 0026](decisions/0026-delete-a-song-with-undo-by-hiding-its-library-row.md)). Every query that reads `library_songs` for an owner says `deleted_at IS NULL`. |
| `sung_readings.owner` | Whose sung reading it is. |
| `word_times.owner` | Whose word timing it is. |
| `cards.owner` | Whose card it is. There is one card per meaning, grammar point, and line **for each owner**, and `card_progress` belongs to its card. |

Migration `006_accounts.sql` gave every song saved before it to the device's library, and every card to the device. `007_admins_and_invites.sql` added `users.admin` and `invites`, and `008_sung_readings.sql` added `sung_readings`.

## Reference data: `dictionary.db`

Built from JMdict and our own grammar list, and replaced whole on update. The app opens it read-only and never writes to it. `internal/dictionary` reads it; `internal/dictionary/dictbuild` builds it.

**Built.** The schema is `internal/dictionary/dictbuild/schema.sql`. Every table is `STRICT`, with `CHECK` limits, and every list column is checked to be a JSON array.

| Table | Holds |
| --- | --- |
| `meta` | `schema_version`, `jmdict_date` (the JMdict release, such as 2026-11-16), `jmdict_simplified_version`, and `built_at`. |
| `tags` | JMdict's codes (`v5s`, `uk`, `rK`) with their descriptions, so the app can show a code in words. |
| `entries` | One row per JMdict entry. `id` is JMdict's own entry number (`ent_seq`), stored in `utanabi.db` as `entry_id`. |
| `entry_forms` | Every spelling of an entry paired with a reading: one row per reading of each kanji spelling (二 as に, ふた, ふ, ふう), then one row per kana spelling, in JMdict order (`position`). `reading` is hiragana, even for katakana words, so a tokenizer's reading matches. `is_kanji`, `common` (JMdict's priority mark; a kanji spelling is common only with a common reading), and `tags`. Indexed by `(form, reading)` and by `reading`. |
| `senses` | Each meaning of an entry: `(entry_id, sense_index)`, with `sense_index` from 0 in JMdict order. `glosses` (English), `pos` (part of speech codes, such as `v5s`, `v1`, `vs-i`, `vk`, `adj-i`, `adj-na`, `n`, `prt`, `exp`, which double as conjugation classes), `misc` (such as `uk`, usually written in kana), `notes`, `fields`, `dialects`, and the spellings the sense is limited to (`applies_to_kanji`, `applies_to_kana`, where `["*"]` means all). |
| `grammar_points` | Our own list, from `internal/dictionary/grammar.json`. One row per **use** of a particle, per conjugation, and per pattern. |

`Lookup(form, reading)` finds the entries with a spelling that matches the form, and the reading when one is given (hiragana or katakana). A form written only in kana also matches the same word in the other kana, since lyrics often write a word in katakana for effect: ホラ finds ほら, おサラバ finds おさらば. Entries spelled exactly as asked come first, then those whose matching spelling is common, then by entry number, capped at 50. Each comes with all its spellings and senses.

### Building it

`task dictionary` (or `make dictionary`) downloads the pinned jmdict-simplified release, the English-only JSON of all of JMdict, checks its SHA-256, and builds `data/dictionary.db`, the server-mode default. `task dictionary OUT=<path>` writes elsewhere. The release, URL, and checksum are pinned together in `internal/dictionary/dictbuild/source.go`. The build writes a temporary file and renames it into place, so a failed build keeps the old dictionary.

The release pinned now is `3.6.2+20261116213322` (JMdict of 2026-11-16). Built, it is 103.8 MB with 219,127 entries, 514,746 spellings, 254,116 senses, 266 tags, and 103 grammar points. The archive is 11.6 MB. It used to be the common-words subset (22,661 entries, 10.6 MB), but lyrics are full of words that subset leaves out (纏う, 見惚れる, 浮つく, この世), so the app now carries all of JMdict.

The app finds the file through the `dictionary_path` setting (`UTANABI_DICTIONARY_PATH` in server mode): `dictionary.db` in the data folder by default, and a relative path is taken from the data folder. Without the file, the app runs with word meanings unavailable and logs one info line. A file built for another schema version stops startup with an error that says so.

**Packaging is a follow-up.** Nothing ships `dictionary.db` with the desktop or mobile apps yet: for now, build it and put it in the data folder yourself. A later change will bundle it with each platform's package and replace it on update.

### Licence and credit

JMdict is the property of the Electronic Dictionary Research and Development Group (EDRDG), used under the Creative Commons Attribution-ShareAlike 4.0 licence. jmdict-simplified converts it to JSON under the same licence. The licence asks us to:

- credit the source in the app's documentation and on its website;
- in desktop and mobile apps, show the credit on a screen reached from a menu, such as About or Sources (a launch screen is not enough);
- in server mode, show it on each page that displays dictionary words, for example in a footer;
- link to the JMdict project page (https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project) and the licence (https://www.edrdg.org/edrdg/licence.html);
- never claim copyright over JMdict material, and share any changed copy of the data under the same licence.

`dictionary.Attribution()` returns the credit text. The app shows it in full on the About screen, reached from Settings, the home screen's gear button (from `AboutService.Info`, in every build, server mode included). The song view, while it shows meanings, and the word sheet each carry a one-line footnote, "Definitions from JMdict · Sources", that links there. `internal/dictionary/testdata/jmdict-eng-common-fixture.json` holds 15 JMdict entries, under the same licence, for tests.

### `grammar_points`

| Column | Rules |
| --- | --- |
| `id` | A stable slug: `ga-subject`, `wa-topic`, `ni-place`, `ni-time`, `ni-target`, `no-possession`, `te-form`, `teiru`, `past`, `potential`. Never renamed or reused. |
| `kind` | `particle`, `conjugation`, or `pattern`. |
| `pattern` | How it's written: が, に, 〜ている, 〜た. |
| `title` | Short: "Subject marker", "Place", "Ongoing action". |
| `meaning` | One plain sentence for a card. |
| `explanation` | A longer explanation for the grammar screen. Write examples inline, Japanese then English, after a colon and split by semicolons (`After a question word it means "any": いつでも, any time; 何度でも, as many times as it takes.`) or in brackets (`(聞いて, listen)`), so the word sheet can set each rule and its examples apart (`frontend/src/lib/explanation.ts`; its test checks every point). |
| `formation` | For conjugations: how it's formed from each conjugation class, in words. The code that does it lives in Go. |
| `standard_id` | For spoken, short, or old forms: the standard form it stands for. `teru` points to `teiru`, `chau` to `te-shimau`. |

**A particle has one row per use,** because that is where its meaning lives. に has rows for place, time, target, and purpose. The word in the line points at the one it is.

The list has 95 rows: 56 particle uses, 23 conjugations, and 16 patterns that songs use often. #9 added 22 so every common particle has a use to point at (ga-but, to-when, no-question, ka-some, the sentence-ending particles, and others) and the ja-nai pattern. The app has the list built in (`dictionary.Grammar`), so particles and conjugations are explained even without `dictionary.db`; the copy in `dictionary.db` is for other readers of the file. It grows as songs need more. A test (`internal/dictionary/dictbuild/grammar_test.go`) checks the file: unique IDs in the shape `utanabi.db` accepts, every required field, a formation for every conjugation, and every `standard_id` naming a standard point of the same kind.

## What is computed, and where

| Shown | Computed from | Where |
| --- | --- | --- |
| Furigana | Each token's `surface` and `reading` (kana in the word is matched in the reading and left bare) | `jtext.Ruby` in Go, sent to the app as ruby pieces (`Line.ruby`) |
| Romaji | Token readings and parts of speech | `jtext.RomajiLine` in Go (modified Hepburn), sent to the app as `Line.romaji` |
| Every form of a verb or adjective | `lemma` and `conj_class` | A conjugator in Go, tested against a table that includes the irregular verbs (する, 来る, 行く, ある, いい) and song forms (〜てる, 〜ちゃう, ら抜き, 〜ぬ) |
| "探す in the 〜ている form" | `lemma` and `word_inflections` in order | Go |
| Example lines for a card | `line_words` with the same entry and sense, or the same grammar point | A query |
| Word-by-word gloss of a line | Each word's `entry_id` and `sense_index` (the meaning used here), and each particle's grammar point | Go, from `line_words` and `dictionary.db` |
| Verse breaks | A change in `stanza` | The app |
| The song's parts | Stanzas and the lines that repeat | Go (`findSections`), saved in `song_sections` |
| The steps to learn it line by line | The parts, the lines, and the song's words | Go (`SongPath`), with their `line` cards saved |
| Your words, by status, with what's due | The library's `line_words`, `cards`, and `card_progress`, and the glosses in `dictionary.db` for an English search | A query on each read (`WordPage`) |
| Search | Titles, artists, line text, readings, dictionary forms | Later: an FTS5 index with the trigram tokenizer |

## Finding words

The songs slice fills `line_words` and `word_inflections` from kagome's tokens and their IPA fields (part of speech and its details, conjugation type and form, base form, reading). The grouping, the steps, and the particle rules are plain Go functions in `internal/features/songs` (`words.go`, `particles.go`), tested with lines run through the real analyzer. Every guess is saved with `analysis_source = 'auto'`.

**When.** Words are found and saved in the same transaction as the tokens when a song is added. A song saved before this gets its words the first time it's opened, like tokens: the line is analysed again for the IPA fields, which `line_tokens` doesn't keep, and the stored readings are kept. When the new tokens don't match the stored ones, the line is left without words. Words found while `dictionary.db` wasn't installed get their entry and sense the first time the song is opened with it. A line that already has words, and any word marked `user`, is never rewritten.

**Grouping.** A content word (noun, pronoun, verb, adjective, adverb, and so on) takes what attaches to it: suffixes (君たち, 食べさせる), the auxiliaries that conjugate it (ない, た, ます, たい, う, ぬ, ず), the particles て, で, and ば, and the helper verbs after the te form (いる, しまう, いく, くる, くれる, みせる, いただく, みる, もらう, あげる, おく, and the spoken てる and ちゃう). So 探し+て+いる is one word, 探す, and 食べ+させ+られ+なかっ+た is one word, 食べる. A な-adjective takes its copula (静かな, 好きだ), and a noun takes する straight after it (勉強する, おサラバする). A few pairs are one word because the dictionary has them whole: a question word with でも (なんでも, だれでも, even when kagome reads でも as で and も), この, その, あの, or どの with まま (このまま), and a number in digits with its counter (1番, looked up as 一番; 2人 as 二人). Particles are words of their own; よか, spoken より, is one particle. の or ん with だ (行くんだ) is the set phrase `n-da`, じゃ or では with ない is `ja-nai`, and だろう or でしょう is the grammar word `darou`. Punctuation, symbols, spaces, and text with no kana or kanji (English, digits on their own) belong to no word. だ and です after a noun stand alone as `auxiliary` words.

**Lemma and reading.** The lemma is the head token's base form, with a noun's prefix and suffixes joined on (お母さん, 田中さん). Its reading is the token's reading with the ending swapped (探し, さがし, and 探す give さがす); 来る is always くる. When the readings don't line up, the reading is left empty.

**Conjugation class.** From kagome's conjugation type: 五段・サ行 is `v5s`, 五段・カ行促音便 (行く) is `v5k-s`, 一段 is `v1`, サ変・スル is `vs-i`, カ変 is `vk`, 形容詞 is `adj-i`, いい is `adj-ix`, a な-adjective is `adj-na`, a noun with する is `vs`, and so on. When the dictionary has the word, the class in its chosen sense wins.

**Steps.** In order, from the attached pieces: させ/せ `causative`, られ `passive`, れ `passive` (or `ra-nuki` after an ichidan or kuru stem: 着れる), ない and ん `negative`, た `past`, たら `conditional-tara`, て/で `te-form`, いる after て `teiru`, てる `te-form` then `teru`, ます `polite-masu`, う/よう `volitional`, たい `tai-want`, ば `conditional-ba`, しまう after て `te-shimau`, みせる, いただく, みる, もらう, あげる, and おく after て `te-miseru`, `te-itadaku`, `te-miru`, `te-morau`, `te-ageru`, and `te-oku`, ちゃう `chau`, ぬ `nu`, ず `zu`, そう `sou-looks`, な after a な-adjective `na-attributive`. A word that ends in a command form gets `imperative`, an adjective in its く form `adverbial`, and a verb stem standing alone (会いに) `continuative`. Pieces it doesn't know add no step.

**Potential verbs.** kagome reads 会えない as 会える, an ichidan verb of its own, and ない. When the dictionary doesn't have 会える as an ichidan verb but has 会う as a godan verb, the word becomes 会う with `potential` as its first step. In the same way, 見れる becomes 見る with `ra-nuki`. Without the dictionary the word stays as kagome read it.

**Particle uses.** From the tokens around the particle, falling back to the most common use: が is `ga-subject` (`ga-but` after a clause), は `wa-topic`, を `wo-object`, の `no-possession` (`no-nominalizer` when kagome marks it a noun, `no-question` at the end, `no-subject` before a verb or ない: 変わることのない), よ `yo-emphasis` (`yo-calling` after a noun when the line goes on: 鏡よ鏡よ), から `kara-because` after a verb, adjective, or auxiliary and otherwise `kara-from`, と `to-quote` when kagome marks a quote or after a closing quote mark, `to-and` before a noun, `to-when` after a clause, and otherwise `to-with`, も after a te form `te-mo`, か after a question word `ka-some`, な after a plain verb `na-prohibition` and otherwise `na-feeling`. に is `ni-purpose` between a verb stem and 行く or 来る, `ni-change` before なる, `ni-time` after a noun kagome marks as a possible adverb (夜) unless it's a place word (上, 中, 前), `ni-target` after a pronoun or a person's name, `ni-destination` when the next verb is one of moving (行く, 帰る, 届く), and otherwise `ni-place`. で is `de-place`; `de-means` isn't guessed. The rest map one to one. A particle with no grammar point at all, which the database refuses, is saved as an `auxiliary` word instead.

**Set phrases.** A noun, then が, を, or に, then a verb is one word when the dictionary has the whole phrase: 気がつく is "notice", not 気 "spirit" and つく "be lit". It keeps the verb's class and steps.

**Meaning.** For each content word: look up the lemma with its reading, then without, then the shorter form (勉強 for 勉強する, 君 for 君たち). Of the entries found, the one with a sense that fits the word's part of speech wins (verb codes for verbs, `n` for nouns, `pn` for pronouns and then `n` (なん is 何 "what", not 難 "difficulty"), `adj-i` for adjectives, and so on), then one whose senses name its conjugation class, then one spelled exactly as the line writes it (ホラ is 法螺 "boasting", not 洞 "hollow", spelled ほら), then one whose spelling of the word is in common use (だれ is 誰 "who", not the rare 垂れ "sauce"), then, for a word written in kana, one marked as usually written in kana (いる is 居る, not 射る), then the dictionary's order, most common first. The sense is the first that fits, or sense 0.

**The gloss.** Never stored. Built in Go when a song is read: a content word's meaning without "to" ("shine"), a short English word for particles where one fits ("'s" for の, "in" for に of place), and otherwise the grammar title in parentheses ("(subject)"). A negative word says so ("not need"). Some grammar words read by context: の after a verb is "(-ing)" and after anything else "(one)", の before よ or ね is "(it's that)", and なんて after a clause is "(to think…)". Without the dictionary, a content word shows its dictionary form, or nothing when that is the word itself.

**Workarounds and known limits.** These are guesses, and the reason `analysis_source` exists. Every correction the app makes for kagome or JMdict, and every case it still gets wrong, is listed in [workarounds](workarounds.md), each with its example and test.

## How it rolls out

| Migration | Adds | Status |
| --- | --- | --- |
| 002 | `lyric_sources` (with its four rows), `songs`, `lyric_lines` | Built. The songs slice uses it. |
| 003 | `line_translations`, `line_tokens`, `line_words`, `word_inflections`, `cards` | Built. The tables are ready, with their rules tested. The songs slice fills `line_tokens` (#8), `line_words`, and `word_inflections` (#9); the code for the rest comes with #11 and #12. |
| 004 | `line_tokens.pos` | Built, with #8. The songs slice saves each token's part of speech for romaji. |
| 008 | `sung_readings` | Built. The songs slice reads each owner's with the song and sets them from the word sheet. |
| 009 | `spotify_links`, `spotify_tracks` | Built. The spotify slice keeps each owner's connection and each song's track. |
| 010 | `spotify_tracks.duration_ms`, `lyric_offsets` | Built. The spotify slice lines each song's lyrics up with its track. |
| 011 | `spotify_links.scopes` | Built. The spotify slice knows whether a connection lets the page play. |
| 012 | `youtube_videos` | Built. The youtube slice keeps each owner's video for their songs, and its offset. |
| 013 | `server_secrets` | Built. The youtube slice keeps the YouTube API key an admin enters, sealed. |
| 014 | `word_times` | Built. The songs slice reads each owner's with the song, finds them in the AMLL TTML DB, and saves the ones you tap. |
| 015 | `song_sections` | Built. The songs slice works out each song's parts the first time it's read, and the study slice learns a song by them, chorus first. |
| 016 | `song_sections` again, with `post_chorus` | Built. The table is made again without its rows, so every song works out its parts again, with pre-choruses and post-choruses apart from the chorus. |
| 017 | `line_translations` again, `translation_settings` | Built. The translations table is made again as 003 has it, which a database made before 003 last changed didn't have (it was empty everywhere), and the translations slice fills it. |
| 018 | `pinned_phrases` | Built. Phrases you pin from a song to practise, with your note and your progress. |
| 019 | `users.beta` | Built. Accounts on the beta, who see the features still being made. |
| 020 | `translation_settings` again, `own_translation` | Built. Translation services with a key (DeepL and hosted AI models), for everyone or, on a server, each account's own with its own sealed key. |
| 021 | `users.suspended_at` | Built. Accounts an admin suspends from the Admin page. |
| 022 | `songs.from_romaji` | Built. Songs whose lyrics came in romaji only, written in Japanese by the app. |
| 023 | `recent_searches`, `recent_songs` | Built. Each owner's recent searches and songs, for the search palette and the phone's search screen. |
| 024 | `library_songs_by_added` | Built. An index for the songs list's default order, newest first (decision 0020). |
| 025 | `library_songs.favourited_at` | Built. Each owner's favourite songs, marked with a heart (decision 0022). |
| 026 | `library_songs.played_at`, `library_songs.played_line`, `library_songs_by_played` | Built. When each owner last played each song and the line they were on, for Recently played and Continue (decision 0023). |
| 029 | `reading_settings` | Built. Each owner's reading settings, one saved setting for the song view and You › Reading (decision 0027). |
| 031 | `study_settings`, `study_days` | Built. Each owner's daily goal and time zone, and the cards they answered each day, for the streak (decision 0030). |
| 032 | `study_days.learned` | Built. The words learned each day, for Learn › Today's learned per week (decision 0032). |
| `dictionary.db` | `meta`, `tags`, `entries`, `entry_forms`, `senses`, `grammar_points` | Built (#9): `task dictionary` and the `internal/dictionary` lookup package, which the songs slice uses for word meanings and the word sheet. Packaging with the apps is a follow-up. |

New columns or tables only come in a new migration file. A merged migration is never edited. `dictionary.db` has its own version number (`dictionary.SchemaVersion`, stored in `meta`), checked at startup.

## Dependencies and content

- `golang.org/x/text`, for Unicode normalization (`internal/common/jtext`). The standard library doesn't have it.
- `github.com/ikawaha/kagome/v2` and its IPA dictionary `github.com/ikawaha/kagome-dict/ipa`, the tokenizer (`internal/common/morph`). Pure Go, with the dictionary embedded in the binary. It adds about 12 MB to the binary and takes about 145 MB of memory once loaded, so it loads on the first line analysed, never at startup. See [architecture](architecture.md). The dictionary comes from mecab-ipadic, whose licence asks that its no-warranty notice ship with copies; `morph.Attribution()` carries it, and the About screen shows it next to JMdict.
- JMdict, through jmdict-simplified, under its licence (CC BY-SA 4.0), which requires credit in the app. See "Licence and credit" above.
- The `grammar_points` list, which we write ourselves.
