import { untrack } from "svelte";
import {
  Service as Songs,
  type Line,
  type RubyPart,
  type Song,
  type Word,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
import {
  Service as Translations,
  type LineEnglish,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/translations";
import { Service as YouTube } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/youtube";
import { deleteSongs } from "./deleting.svelte";
import { toAppError, type AppError } from "./errors";
import { setFavourite } from "./favourites.svelte";
import { PlayedSaver } from "./lastPlayed";
import { meaningsCache } from "./meaningsCache";
import { fromSongView, leftSongView } from "./nowPlaying.svelte";
import { placeholderLines, placeholderSections } from "./placeholders";
import { loadPlayer, playerFor, savePlayer, type Player } from "./players";
import { autoplay, playNext, queue } from "./queue.svelte";
import { account } from "./account.svelte";
import { aidsOf, reading } from "./reading.svelte";
import { songOpened } from "./recents.svelte";
import { homeHref, songHref } from "./route";
import { SongPins } from "./songPins.svelte";
import { sourceLabel } from "./sources";
import { lineProgress, lineSweep, songPace, sweepPieces } from "./sweep";
import { tapAt, tappedAll, tapStops, type Tapping } from "./taps";

// The song view's state and actions, shared by its phone and desktop layouts (screens/phone/Song.svelte and
// screens/desktop/Song.svelte): the song and the line you're on, the player its lyrics follow (Spotify or the song's
// YouTube video) and the sweep across the sung line, the English, word timing and tapping along, pinned lines, the
// heart, and deleting the song. Made while its screen starts, since it starts effects of its own.

// What the screen's player is to the song view: Spotify's bar or the YouTube panel.
export interface SongPlayerControl {
  lyricsNow(): number | null;
  togglePlay(): void;
  seek(ms: number): void;
  // What its own buttons do, when the screen keeps them elsewhere (the phone's More sheet).
  actions?(): { label: string; run: () => void }[];
}

// A word of the song: the line it's in (by index) and the piece of that line it's written in.
export interface WordPlace {
  line: number;
  piece: number;
}

export const playerNames: Record<Player, string> = { spotify: "Spotify", youtube: "YouTube" };

// The pieces of a line that are words, in the order they're sung: what ← and → step through.
export function wordPieces(line: Pick<Line, "pieces" | "words"> | undefined): number[] {
  return (line?.pieces ?? []).flatMap((p, j) => (p.word >= 0 && line?.words?.[p.word] ? [j] : []));
}

// The word by steps from at: the next or previous word of the current line, on into the lines either side when it
// runs out. From a word on another line (or none), it's the current line's first word going on, its last going back.
export function stepWord(
  lines: readonly Pick<Line, "pieces" | "words">[],
  current: number,
  at: WordPlace | null,
  by: 1 | -1,
): WordPlace | null {
  const here = wordPieces(lines[current]);
  if (at === null || at.line !== current) {
    const piece = by > 0 ? here[0] : here[here.length - 1];
    if (piece !== undefined) {
      return { line: current, piece };
    }
  } else {
    const next = here[here.indexOf(at.piece) + by];
    if (next !== undefined) {
      return { line: current, piece: next };
    }
  }
  for (let i = current + by; i >= 0 && i < lines.length; i += by) {
    const there = wordPieces(lines[i]);
    const piece = by > 0 ? there[0] : there[there.length - 1];
    if (piece !== undefined) {
      return { line: i, piece };
    }
  }
  return at;
}

// The items by a key of theirs, for looking up; never changed once made, so nothing reactive is needed.
function keyed<K, V>(items: readonly V[], key: (item: V) => K): ReadonlyMap<K, V> {
  return new Map(items.map((item) => [key(item), item]));
}

function stillMotion(): boolean {
  return window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;
}

// Scrolls line i into the middle of its lyrics, at once or smoothly.
export function scrollToLine(i: number, smooth = true) {
  document
    .getElementById(`line-${i}`)
    ?.scrollIntoView({ block: "center", behavior: smooth && !stillMotion() ? "smooth" : "auto" });
}

// The players the last song view found, so the next song, opened from the queue, shows its player at once rather
// than waiting to ask again. Kept per signed-in account.
let lastPlayers: { who: string; players: Player[]; search: boolean } | null = null;

function who(): string {
  return account.me?.user ?? "";
}

// How long autoplay waits for the player to start before it says Play needs a tap: a browser that won't start a
// video by itself, as an iPhone's won't, never starts it.
export const autoplayWaitMs = 4000;

export class SongScreen {
  readonly id: number;
  song = $state<Song | null>(null);
  failure = $state<AppError | null>(null);
  current = $state(0);
  deleting = $state(false);
  // Your reading settings, as the switches the lyrics read; the song's Reading choices and Settings change them.
  aids = $derived(aidsOf(reading.value));

  // While the lyrics follow the player, Spotify or YouTube, the sung line moves with the song, and a picked line
  // jumps the song there.
  following = $state(false);
  bar = $state<SongPlayerControl | undefined>();
  // What the player says, for a play button of the screen's own.
  playing = $state(false);
  canPlay = $state(false);

  // The players there are to follow: Spotify once you've connected it, and YouTube on a server. Your choice between
  // them is remembered on this device.
  available = $state<Player[]>([]);
  youtubeSearch = $state(false);
  chosen = $state<Player>(loadPlayer());
  player = $derived(playerFor(this.chosen, this.available));

  lines = $derived(this.song?.lines ?? []);
  // While the song loads, stand-in lines and parts go through the same markup, as a skeleton in the song's shape.
  loading = $derived(this.song === null && this.failure === null);
  shown = $derived(this.loading ? placeholderLines() : this.lines);
  // The song's parts, by the line each starts at, for the heading over it.
  partAt = $derived(keyed(this.loading ? placeholderSections() : (this.song?.sections ?? []), (s) => s.firstLine));

  // The lyric time, read from the player every frame while the lyrics follow it, and how far through each piece of
  // the current line the singing is, for the sweep across it. A line sung in English is cut into its words, so it
  // sweeps word by word too, and the song's pace, measured once from its lines, ends each line's sweep when its
  // words are sung, not when the next line starts after a pause.
  clock = $state<number | null>(null);
  swept = $derived(this.lines.map((l) => ({ ...l, pieces: sweepPieces(l) })));
  pace = $derived(songPace(this.swept));
  sung = $derived(lineSweep(this.swept, this.current, this.clock, this.pace));
  // How far through the sung line the singing is as a whole, for its English, which sweeps along with it.
  sungEnglish = $derived(lineProgress(this.swept[this.current]?.pieces ?? [], this.sung));

  // JMdict's licence asks for a credit wherever its meanings show, so the footnote appears only when they do.
  hasDefinitions = $derived(this.lines.some((l) => (l.words ?? []).some((w) => w.entryId > 0)));

  // Each line in English, as the translation model put it, once the English aid is on: kept from before, or
  // translated now, once, and kept for next time. None until then.
  english = $state<ReadonlyMap<number, LineEnglish> | null>(null);
  englishModel = $state("");
  // What's in the way of the English, shown over the lyrics: no model chosen yet, a translation under way, or a
  // translation that failed.
  englishNote = $state<{ kind: "setup" | "busy" | "failed"; text: string } | null>(null);
  englishBusy = $state(false);
  #englishAsked = false;
  // Whether a model can translate, and whether you can choose one: what translates for everyone, or on a server a
  // service of your own.
  translation = $state<{ available: boolean; canManage: boolean } | null>(null);
  // For the Reading choices' word under English, when no model translates yet.
  englishSetup = $derived<"manage" | "ask" | null>(
    this.translation && !this.translation.available ? (this.translation.canManage ? "manage" : "ask") : null,
  );

  source = $derived.by(() => {
    if (!this.song || this.song.source === "user") {
      return "";
    }
    return sourceLabel(this.song.source) + (this.lines.some((l) => l.startMs !== null) ? ", synced" : "");
  });

  // The timing databases word times can be looked up in, when they're on, and how much of the song is timed.
  timingSources = $state<string[]>([]);
  synced = $derived(this.lines.filter((l) => l.startMs !== null).length);
  timed = $derived(this.lines.filter((l) => (l.times ?? []).length > 0).length);
  timedByYou = $derived(this.lines.filter((l) => (l.times ?? []).length > 0 && l.timesBy === "user").length);

  // Tapping along: while it's on, each tap times the next word of the line being sung. A line is saved once all its
  // words are tapped, or when the song moves on from it.
  tappingOn = $state(false);
  tapping = $state<Tapping | null>(null);
  tapNote = $state("");
  tapLine = $derived(this.tapping ? this.lines[this.tapping.line] : undefined);
  tapProgress = $derived(
    this.tapping && this.tapLine
      ? `Line ${this.tapping.line + 1}: ${this.tapping.times.length} of ${tapStops(this.tapLine).length} words`
      : "Tap as each word starts",
  );

  // The song's pinned lines, for Pin line on the line you're on, as Learn line by line pins it.
  readonly pins: SongPins;
  currentLine = $derived(this.loading ? undefined : this.lines[this.current]);
  linePinned = $derived.by(() => (this.currentLine ? this.pins.of([this.currentLine]) !== undefined : false));

  // How far into the song: the player's time while the lyrics follow it, else where the line you're on starts.
  elapsedMs = $derived(this.clock ?? this.currentLine?.startMs ?? null);

  // What plays next (lib/queue.svelte.ts): the list the song was opened from, and the songs either side of it there.
  upNext = $derived(queue.next);
  previousSong = $derived(queue.previous);
  queueName = $derived(queue.active ? queue.name : "");
  autoplayOn = $derived(autoplay.on);
  // Opened to play at once, as the next song at the end of one; until it plays, and whether the wait has gone on so
  // long that it needs a tap on Play (an iPhone won't start a new video by itself).
  readonly autoplay: boolean;
  #autoplayWaiting = $state(false);
  #autoplayWaited = $state(false);
  needsTap = $derived(this.#autoplayWaiting && this.#autoplayWaited && !this.playing);

  constructor(id: number, openAt: () => number | undefined) {
    this.id = id;
    this.pins = new SongPins(id);
    // The song view is keyed by its song in App.svelte, so the saver it starts with is the one it keeps.
    const played = new PlayedSaver(id);

    queue.opened(id);
    this.autoplay = queue.takeAutoplay(id);
    this.#autoplayWaiting = this.autoplay;

    const known = lastPlayers?.who === who() ? lastPlayers : null;
    if (known) {
      this.available = known.players;
      this.youtubeSearch = known.search;
    }
    Promise.all([Spotify.Status().catch(() => null), YouTube.Status().catch(() => null)]).then(([spotify, youtube]) => {
      const there: Player[] = [];
      if (spotify?.enabled && spotify.connected) {
        there.push("spotify");
      }
      if (youtube?.enabled) {
        there.push("youtube");
        this.youtubeSearch = youtube.searchable;
      }
      if (there.join() !== this.available.join()) {
        this.available = there;
      }
      lastPlayers = { who: who(), players: there, search: this.youtubeSearch };
    });

    Translations.Status()
      .then((s) => (this.translation = { available: s.available, canManage: s.canManage || s.canChoose }))
      .catch(() => (this.translation = null));

    Songs.TimingSources()
      .then((names) => (this.timingSources = names ?? []))
      .catch(() => (this.timingSources = []));

    const loaded = (found: Song) => {
      this.song = found;
      songOpened(found.id);
      // Fetch every word's meanings now, in one call, so a word's details open at once.
      void meaningsCache.preload((found.lines ?? []).flatMap((line) => line.words ?? []));
      void this.pins.load();
      // And the next song, so moving on to it shows it at once.
      queue.readAhead();
    };
    // The next song in the queue was read ahead while the one before played: it shows at once, with no wait.
    const ahead = queue.takeAhead(id);
    if (ahead) {
      loaded(ahead);
    } else {
      Songs.Get(id)
        .then(loaded)
        .catch((err: unknown) => (this.failure = toAppError(err)));
    }

    // Autoplay's wait: over once the song plays; past autoplayWaitMs, Play says it needs a tap.
    $effect(() => {
      if (this.playing) {
        this.#autoplayWaiting = false;
      }
    });
    $effect(() => {
      if (!this.#autoplayWaiting) {
        return;
      }
      const timer = setTimeout(() => (this.#autoplayWaited = true), autoplayWaitMs);
      return () => clearTimeout(timer);
    });

    $effect(() => {
      if (!this.following) {
        this.clock = null;
        return;
      }
      let frame = 0;
      const tick = () => {
        this.clock = this.bar?.lyricsNow() ?? null;
        frame = requestAnimationFrame(tick);
      };
      frame = requestAnimationFrame(tick);
      return () => cancelAnimationFrame(frame);
    });

    $effect(() => {
      if (this.aids.english && this.song !== null && !this.#englishAsked) {
        this.#englishAsked = true;
        void this.loadEnglish(false);
      }
    });

    // Opened at a line, such as a pinned line's: that line is the current one, in the middle of the screen. Once for
    // each line asked for, so the song being updated later, by a sung reading, doesn't move you back.
    let placedAt: number | undefined;
    $effect(() => {
      const at = openAt();
      if (at === undefined || this.song === null || placedAt === at) {
        return;
      }
      placedAt = at;
      const i = (this.song.lines ?? []).findIndex((l) => l.position === at);
      if (i < 0) {
        return;
      }
      untrack(() => (this.current = i));
      requestAnimationFrame(() => scrollToLine(i, false));
    });

    // While the lyrics follow a player, the other screens can take you back here, to the line you're on.
    $effect(() => {
      if (this.song && this.player) {
        fromSongView(
          {
            songId: id,
            title: this.song.title,
            artist: this.song.artist,
            player: this.player,
            line: this.lines[this.current]?.position,
          },
          this.following,
        );
      }
    });
    $effect(() => () => leftSongView());

    // Where you are in the song, for Recently played and the phone's Continue: the line you open it at at once, then
    // the line as it moves, now and then, and the last one as you leave (lib/lastPlayed.ts).
    $effect(() => {
      const at = this.lines[this.current]?.position;
      if (this.song !== null && at !== undefined) {
        played.at(at);
      }
    });
    $effect(() => () => played.flush());
  }

  // The song came to its end: with autoplay on, the next song in the queue opens and plays. True when it did.
  ended = (): boolean => playNext();

  // The next song in the queue (by 1) or the one before it (by -1), playing if this one is.
  skip = (by: 1 | -1) => {
    queue.go(by, this.playing);
  };

  playState = (playing: boolean, canPlay: boolean) => {
    this.playing = playing;
    this.canPlay = canPlay;
  };

  choosePlayer = (p: Player) => {
    this.chosen = p;
    this.following = false;
    // When storage refuses, the choice still holds until the screen closes.
    savePlayer(p);
  };

  async loadEnglish(again: boolean) {
    this.englishBusy = true;
    this.englishNote = null;
    try {
      let found = again ? null : await Translations.SongEnglish(this.id);
      if (found === null || (found.lines ?? []).length === 0) {
        const status = await Translations.Status();
        this.translation = { available: status.available, canManage: status.canManage || status.canChoose };
        if (!status.available) {
          this.englishNote = {
            kind: "setup",
            text: this.translation.canManage
              ? "English needs a translation model. Choose one in Settings, under Translation."
              : "English needs a translation model, which an admin chooses in Settings.",
          };
          return;
        }
        this.englishNote = { kind: "busy", text: `Translating this song with ${status.model}…` };
        found = await Translations.Translate(this.id, again);
      }
      this.english = keyed(found.lines ?? [], (l) => l.position);
      this.englishModel = found.model;
      this.englishNote = null;
    } catch (err) {
      this.englishNote = { kind: "failed", text: toAppError(err).message };
    } finally {
      this.englishBusy = false;
    }
  }

  // The heart: marks the song as one of your favourites, or unmarks it, at once, and back with a toast if the server
  // says no.
  toggleFavourite = () => {
    if (!this.song) {
      return;
    }
    const was = this.song.favourite;
    void setFavourite(this.id, !was, (on) => {
      if (this.song) {
        this.song.favourite = on;
      }
    });
  };

  // Picks a line: a tap or click on it, the arrow keys, or the player's previous and next. While the lyrics follow
  // the player, the song jumps there.
  select = (i: number) => {
    this.current = i;
    const startMs = this.lines[i]?.startMs;
    if (this.following && startMs !== null && startMs !== undefined) {
      this.bar?.seek(startMs);
    }
  };

  // The previous or next line, as a tap on it does, scrolled to the middle.
  step = (by: number) => {
    const to = Math.min(this.lines.length - 1, Math.max(0, this.current + by));
    if (to === this.current) {
      return;
    }
    this.select(to);
    scrollToLine(to);
  };

  // The song moving on while the lyrics follow the player.
  follow = (i: number) => {
    if (i === this.current) {
      return;
    }
    this.current = i;
    scrollToLine(i);
  };

  // Pins the line you're on to practise in Learn, or unpins it when it's pinned, with Undo either way.
  pinLine = () => {
    this.togglePin(this.current);
  };

  // Pins or unpins line i, such as one right-clicked on the desktop.
  togglePin = (i: number) => {
    const line = this.loading ? undefined : this.lines[i];
    if (line?.text) {
      void this.pins.toggle([line]);
    }
  };

  // Whether line i is pinned whole.
  pinnedAt(i: number): boolean {
    const line = this.lines[i];
    return line ? this.pins.of([line]) !== undefined : false;
  }

  // The word at a place in the song, with the furigana of the piece it's written in.
  wordAt(at: WordPlace | null): { word: Word; ruby: RubyPart[]; line: number } | null {
    if (at === null) {
      return null;
    }
    const line = this.lines[at.line];
    const piece = line?.pieces?.[at.piece];
    const word = piece && piece.word >= 0 ? line?.words?.[piece.word] : undefined;
    return line && piece && word ? { word, ruby: piece.ruby ?? [], line: line.position } : null;
  }

  // Saves how a word is sung, and returns the word as it is now. A failure is the caller's to show.
  async setSung(line: number, firstToken: number, sungAs: string): Promise<{ word: Word; ruby: RubyPart[] } | null> {
    const updated = await Songs.SetSungReading({ songId: this.id, line, firstToken, reading: sungAs });
    this.song = updated;
    const shown = updated.lines?.find((l) => l.position === line);
    const index = shown?.words?.findIndex((w) => w.firstToken === firstToken) ?? -1;
    const piece = shown?.pieces?.find((p) => p.word === index);
    const word = shown?.words?.[index];
    return word && piece ? { word, ruby: piece.ruby ?? [] } : null;
  }

  #showTimes(index: number, times: { at: number; ms: number }[], by: string) {
    if (!this.song) {
      return;
    }
    this.song = {
      ...this.song,
      lines: this.lines.map((l, i) => (i === index ? { ...l, times, timesBy: times.length > 0 ? by : "" } : l)),
    };
  }

  async #saveTapped(t: Tapping) {
    const line = this.lines[t.line];
    if (!line || t.times.length === 0) {
      return;
    }
    try {
      const saved = await Songs.SetLineTimes({ songId: this.id, line: line.position, times: t.times });
      this.#showTimes(t.line, saved ?? [], "user");
      this.tapNote = "";
    } catch (err) {
      this.tapNote = toAppError(err).message;
    }
  }

  startTapping = () => {
    this.tappingOn = true;
    this.tapping = null;
    this.tapNote = "";
  };

  tap = () => {
    const ms = this.bar?.lyricsNow() ?? null;
    if (ms === null) {
      this.tapNote = "Play the song to tap along.";
      return;
    }
    const next = tapAt(this.lines, this.tapping, ms);
    if (!next) {
      return;
    }
    if (this.tapping && this.tapping.line !== next.line && !tappedAll(this.lines, this.tapping)) {
      void this.#saveTapped(this.tapping);
    }
    this.tapping = next;
    this.#showTimes(next.line, next.times, "user");
    if (tappedAll(this.lines, next)) {
      void this.#saveTapped(next);
    }
  };

  stopTapping = () => {
    if (this.tapping && !tappedAll(this.lines, this.tapping)) {
      void this.#saveTapped(this.tapping);
    }
    this.tapping = null;
    this.tappingOn = false;
  };

  async #reload() {
    this.song = await Songs.Get(this.id);
  }

  findTimes = async () => {
    const found = await Songs.FindWordTimes(this.id);
    await this.#reload();
    return found;
  };

  clearTimes = async () => {
    await Songs.ClearWordTimes(this.id);
    await this.#reload();
  };

  // Deletes the song at once and goes back to the library, with Undo, which brings it back and opens it again.
  remove = async () => {
    this.deleting = true;
    const at = songHref(this.id);
    const ok = await deleteSongs([{ id: this.id, title: this.song?.title ?? "the song" }], undefined, () => {
      window.location.hash = at;
    });
    if (ok) {
      window.location.replace(homeHref);
    } else {
      this.deleting = false;
    }
  };
}
