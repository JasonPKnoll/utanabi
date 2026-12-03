<script lang="ts">
  import ArrowRightIcon from "@lucide/svelte/icons/arrow-right";
  import BookOpenIcon from "@lucide/svelte/icons/book-open";
  import CheckIcon from "@lucide/svelte/icons/check";
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import { toastError } from "../lib/toasts.svelte";
  import {
    Service as Songs,
    type Match,
    type SearchResult,
    type Summary,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
  import { Service as YouTube } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/youtube";
  import { bestFit, fittingFirst, fitsLength, linkKind, linkNames, type LinkKind } from "../lib/links";
  import SongBuilding from "../components/SongBuilding.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { buildingAtLeastMs, holdFor } from "../lib/hold";
  import { aboutHref, addHref, dictionaryFor, homeHref, songHref } from "../lib/route";
  import { liveSearch } from "../lib/liveSearch";
  import { initial } from "../lib/lyrics";
  import { Recents } from "../lib/recents.svelte";
  import { noFilters } from "../lib/songList";
  import { formatDuration } from "../lib/sources";

  // shared is a search to run on arrival: a YouTube or Spotify link shared to Utanabi from another app.
  let { query: shared = "" }: { query?: string } = $props();

  // The screen is made anew for each search shared in (App keys it on the query), so only its first value counts.
  const arrival = untrack(() => shared);
  let query = $state(arrival);
  // The song a pasted YouTube or Spotify link is of, once it's looked up: its lyrics are searched for, those as long
  // as its video or track first, and the song added from them gets the link as its video or track.
  type LinkedSong = { kind: LinkKind; link: string; title: string; artist: string; durationMs: number };
  let linked = $state<LinkedSong | null>(null);
  let searching = $state(false);
  let searched = $state("");
  let matches = $state<Match[]>([]);
  let unavailable = $state<string[]>([]);
  let failure = $state<AppError | null>(null);
  let adding = $state<string | null>(null);
  let addingTitle = $derived(matches.find((m) => m.sourceRef === adding)?.title ?? "");
  let input: HTMLInputElement | undefined = $state();

  // Opening the screen means you're about to type, so the field is ready; a search shared in runs instead.
  $effect(() => {
    if (arrival === "") {
      input?.focus();
    }
  });
  // The online sources that are on. Null until the app answers; empty when search is switched off in settings.
  let sourceNames = $state<string[] | null>(null);

  Songs.SearchSources()
    .then((names) => (sourceNames = names ?? []))
    .catch((err: unknown) => (failure = toAppError(err)));

  // Whether online lyrics search is on. Until the app answers, it's taken to be, the usual case.
  const online = $derived(sourceNames === null || sourceNames.length > 0);

  // Before you type, your recent searches and the songs you opened lately; as you type, your own songs that match,
  // over what's found online (lib/recents.svelte.ts). The phone's Library search opens this screen, so it finds your
  // own songs even with online search off.
  const recents = new Recents();
  void recents.load();
  // Null until your songs have been searched for what's typed.
  let mine = $state<Summary[] | null>(null);
  const own = liveSearch({
    run: (q) => Songs.ListPage({ query: q, sort: "", limit: 5, cursor: "" }, noFilters),
    onbusy: () => {},
    onresult: (_q, page) => (mine = page.items ?? []),
    // Only a help over the search: a failure leaves your songs out.
    onerror: () => (mine = []),
    onclear: () => (mine = null),
    wait: 150,
  });
  $effect(() => () => own.stop());

  // A link is a song to find online, never one of yours.
  function findOwn(q: string, now = false) {
    if (linkKind(q) !== null) {
      own.type("");
    } else if (now) {
      own.now(q);
    } else {
      own.type(q);
    }
  }

  let queryError = $derived(failure?.code === "invalid_input" && failure.field === "query" ? failure.message : null);

  type Found = { result: SearchResult; linked: LinkedSong | null };
  type Cancellable<T> = Promise<T> & { cancel?: () => void };

  // Searches for q, or for the song q links to: the link is looked up first, then its song's lyrics are searched for
  // by title and artist, and by title alone when that finds none. Cancelling it cancels the step under way.
  function find(q: string): Cancellable<Found> {
    let current: { cancel?: () => void } | null = null;
    let cancelled = false;
    const step = <T,>(p: Cancellable<T>): Cancellable<T> => {
      current = p;
      if (cancelled) {
        p.cancel?.();
      }
      return p;
    };
    const run = async (): Promise<Found> => {
      const kind = linkKind(q);
      if (kind === null) {
        return { result: await step(Songs.Search(q)), linked: null };
      }
      const song = kind === "youtube" ? await step(YouTube.FromLink(q)) : await step(Spotify.FromLink(q));
      const found = { kind, link: q.trim(), title: song.title, artist: song.artist, durationMs: song.durationMs };
      let result = await step(Songs.Search(`${song.title} ${song.artist}`.trim()));
      if ((result.matches ?? []).length === 0 && song.artist !== "") {
        result = await step(Songs.Search(song.title));
      }
      return { result, linked: found };
    };
    const promise: Cancellable<Found> = run();
    promise.cancel = () => {
      cancelled = true;
      current?.cancel?.();
    };
    return promise;
  }

  // Results come as you type, once you pause; Enter searches at once. Only the newest search's answer shows.
  const live = liveSearch({
    run: find,
    onbusy: (busy) => (searching = busy),
    onresult: (q, found) => {
      failure = null;
      linked = found.linked;
      matches = fittingFirst(found.result.matches ?? [], linked?.durationMs ?? 0);
      unavailable = found.result.unavailable ?? [];
      searched = linked ? linked.title : q;
      // From a link, lyrics as long as its track or video are the song's own: they're added without asking, or
      // opened when they're in the library already. Without such lyrics, you choose.
      const best = linked ? bestFit(matches, linked.durationMs) : null;
      if (best && best.songId > 0) {
        window.location.replace(songHref(best.songId));
      } else if (best) {
        void add(best);
      }
    },
    onerror: (err) => {
      linked = null;
      failure = toAppError(err);
    },
    onclear: () => {
      linked = null;
      matches = [];
      unavailable = [];
      searched = "";
    },
  });
  $effect(() => () => live.stop());
  if (arrival !== "") {
    live.now(arrival);
    findOwn(arrival, true);
  }

  // Keeps what you searched among your recent searches, unless it's a link.
  function remember(q: string) {
    if (linkKind(q) === null) {
      recents.add(q);
    }
  }

  function search(event: SubmitEvent) {
    event.preventDefault();
    if (online) {
      live.now(query);
    }
    findOwn(query, true);
    remember(query);
  }

  // A recent search, searched again.
  function again(q: string) {
    query = q;
    failure = null;
    if (online) {
      live.now(q);
    }
    findOwn(q, true);
    remember(q);
  }

  async function add(match: Match) {
    if (adding !== null) {
      return;
    }
    adding = match.sourceRef;
    failure = null;
    remember(query);
    const started = Date.now();
    try {
      const song = await Songs.AddFromSource(match.source, match.sourceRef);
      // The song came from a link: the link is its video or track. The song is added either way.
      if (linked) {
        try {
          await (linked.kind === "youtube"
            ? YouTube.SetVideo(song.id, linked.link)
            : Spotify.SetTrack(song.id, linked.link));
        } catch (err) {
          toastError(err);
        }
      }
      await holdFor(started, buildingAtLeastMs);
      window.location.replace(songHref(song.id));
    } catch (err) {
      toastError(err);
      adding = null;
    }
  }

  function details(match: Match): string {
    return [match.artist || "Unknown artist", match.album, formatDuration(match.durationMs)]
      .filter((part) => part !== "")
      .join(" · ");
  }
</script>

{#if adding !== null}
  <SongBuilding title={addingTitle} />
{/if}

<!-- One of your songs: a recent one, or one that matches what's typed (q), which is kept as a recent search. -->
{#snippet songRow(song: { id: number; title: string; artist: string }, q = "")}
  <a class="mine" href={songHref(song.id)} onclick={() => q.trim() !== "" && remember(q)}>
    <span class="tile" aria-hidden="true">{initial(song.title)}</span>
    <span class="text">
      <span class="title">{song.title}</span>
      <span class="sub">{song.artist || "Unknown artist"}</span>
    </span>
  </a>
{/snippet}

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={homeHref} aria-label="Back to your songs">
      <ChevronLeftIcon size={22} />
    </a>
    <h1 class="visually-hidden">Find a song</h1>
    <form onsubmit={search} role="search" novalidate>
      <label for="search-query" class="visually-hidden"
        >{online ? "Song title, artist, or a YouTube or Spotify link" : "Search your songs"}</label
      >
      <div class="field" class:invalid={queryError !== null}>
        <SearchIcon size={18} />
        <input
          id="search-query"
          type="search"
          bind:this={input}
          bind:value={query}
          oninput={() => {
            failure = null;
            if (online) {
              live.type(query);
            }
            findOwn(query);
          }}
          placeholder={online ? "Song, artist, or a YouTube or Spotify link" : "Search your songs"}
          enterkeyhint="search"
          autocomplete="off"
          aria-invalid={queryError !== null}
          aria-describedby={queryError ? "search-query-error" : undefined}
        />
        <button class="go" type="submit" aria-label="Search">
          {#if searching}
            <span class="spinner" aria-hidden="true"></span>
          {:else}
            <ArrowRightIcon size={18} />
          {/if}
        </button>
      </div>
    </form>
  </header>

  {#if queryError}
    <p id="search-query-error" class="error">{queryError}</p>
  {/if}

  <main aria-live="polite">
    {#if !online}
      <p class="notice">
        Online lyrics search is turned off. You can still find your own songs here, and add songs with your own lyrics.
      </p>
    {/if}

    {#if failure && failure.code !== "invalid_input"}
      <p class="alert" role="alert">{failure.message}</p>
    {:else if failure?.code === "invalid_input" && failure.field !== "query"}
      <p class="alert" role="alert">{failure.message}</p>
    {/if}

    {#if unavailable.length > 0}
      <p class="notice">
        {unavailable.join(", ")}
        {unavailable.length === 1 ? "isn't" : "aren't"} answering right now. Try again in a moment, or add your own lyrics.
      </p>
    {/if}

    {#if linked}
      <p class="linked" role="status">
        From {linkNames[linked.kind]}: <strong>{linked.title}</strong>{linked.artist ? ` by ${linked.artist}` : ""}.
        Pick its lyrics{linked.durationMs > 0 ? ", the ones as long as it first" : ""}, and the song gets this {linked.kind ===
        "youtube"
          ? "video"
          : "track"}.
      </p>
    {/if}

    {#if online && searched === "" && !failure && unavailable.length === 0}
      <p class="muted hint">Search by title or artist, in Japanese or rōmaji, or paste a YouTube or Spotify link.</p>
    {/if}

    {#if query.trim() === ""}
      {#if recents.searches.length > 0}
        <section aria-labelledby="recent-searches">
          <div class="section-head">
            <h2 id="recent-searches" class="label">Recent searches</h2>
            <button type="button" class="clear" aria-label="Clear recent searches" onclick={() => recents.clear()}
              >Clear</button
            >
          </div>
          <ul class="plain">
            {#each recents.searches.slice(0, 8) as recent (recent.query)}
              <li>
                <button type="button" class="again" onclick={() => again(recent.query)}>
                  <HistoryIcon size={18} />
                  <span class="title">{recent.query}</span>
                </button>
              </li>
            {/each}
          </ul>
        </section>
      {/if}
      {#if recents.songs.length > 0}
        <section aria-labelledby="recent-songs">
          <h2 id="recent-songs" class="label">Recent songs</h2>
          <ul class="plain">
            {#each recents.songs.slice(0, 8) as song (song.id)}
              <li>{@render songRow(song)}</li>
            {/each}
          </ul>
        </section>
      {/if}
    {:else if mine !== null}
      <section aria-labelledby="your-songs">
        <h2 id="your-songs" class="label">Your songs</h2>
        {#if mine.length === 0}
          <p class="muted none">None of your songs match “{query.trim()}”.</p>
        {:else}
          <ul class="plain">
            {#each mine as song (song.id)}
              <li>{@render songRow(song, query)}</li>
            {/each}
          </ul>
        {/if}
      </section>
    {/if}

    {#if query.trim() !== "" && linkKind(query) === null}
      <!-- What you typed may be a word rather than a song: Learn's dictionary looks it up, as the desktop's search
           palette offers too. -->
      <section aria-labelledby="look-up">
        <h2 id="look-up" class="label">Dictionary</h2>
        <a class="again" href={dictionaryFor(query.trim())}>
          <BookOpenIcon size={18} />
          <span class="title">Look up “{query.trim()}” in the dictionary</span>
        </a>
      </section>
    {/if}

    {#if searched !== "" && matches.length === 0 && unavailable.length === 0}
      <div class="empty">
        <p class="empty-title">No songs found for “{searched}”</p>
        <p class="muted">Try the title in Japanese or in rōmaji, or add the lyrics yourself.</p>
      </div>
    {:else if matches.length > 0}
      <h2 class="label">Online</h2>
      <ul class="results">
        {#each matches as match (match.source + match.sourceRef)}
          <li class="result">
            <div class="text">
              <span class="title">{match.title}</span>
              <span class="sub">
                {details(match)}
                {#if match.synced}<span class="chip accent">Synced</span>{/if}
                {#if linked && fitsLength(match.durationMs, linked.durationMs)}<span class="chip accent"
                    >Same length</span
                  >{/if}
              </span>
            </div>
            {#if match.songId > 0}
              <a class="saved" href={songHref(match.songId)} aria-label={`${match.title} is in your library`}>
                <CheckIcon size={20} />
              </a>
            {:else}
              <button
                type="button"
                class="add"
                onclick={() => add(match)}
                disabled={adding !== null}
                aria-label={`Add ${match.title} to your library`}
              >
                {#if adding === match.sourceRef}
                  <span class="spinner" aria-hidden="true"></span>
                {:else}
                  <PlusIcon size={20} />
                {/if}
              </button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    <p class="fallback">
      <a href={addHref}>{searched !== "" || unavailable.length > 0 ? "Can't find it? " : "Or "}Add your own lyrics</a>
    </p>
  </main>

  {#if sourceNames?.includes("LRCLIB")}
    <p class="footnote credit">
      Search by LRCLIB, a free community lyrics database · <a href={aboutHref}>Sources</a>
    </p>
  {/if}
</div>

<style>
  form {
    flex: 1;
    min-width: 0;
    padding-right: 8px;
  }

  .field {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 44px;
    padding: 0 4px 0 14px;
    border: 1px solid transparent;
    border-radius: 22px;
    background: var(--surface);
    color: var(--muted);
  }

  .field:focus-within {
    border-color: var(--link);
    box-shadow: 0 0 0 1px var(--link);
  }

  .field.invalid {
    border-color: var(--danger);
  }

  .field input {
    flex: 1;
    min-width: 0;
    height: 100%;
    padding: 0;
    border: 0;
    outline: none;
    background: transparent;
    color: var(--fg);
    font-size: 1rem;
  }

  .go {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 0;
    border-radius: 18px;
    background: var(--accent);
    color: var(--on-accent);
  }

  .go:disabled {
    opacity: 0.7;
  }

  .error {
    margin: 4px 4px 0;
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 12px 0;
  }

  .label {
    margin: 0;
    padding: var(--space-2) 0 var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .clear {
    min-height: var(--tap);
    padding: 0 var(--space-1);
    border: 0;
    background: none;
    color: var(--link);
    font-weight: 600;
  }

  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .plain li + li {
    border-top: 1px solid var(--hairline);
  }

  .again,
  .mine {
    box-sizing: border-box;
    width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 52px;
    padding: var(--space-1) 0;
    border: 0;
    background: none;
    color: var(--fg);
    text-align: left;
    text-decoration: none;
  }

  .again {
    color: var(--muted);
  }

  .again .title {
    color: var(--fg);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .mine:hover {
    color: var(--fg);
  }

  .mine .title,
  .mine .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tile {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    color: var(--link);
    font-weight: 700;
  }

  .none {
    margin: 0;
    padding: var(--space-1) 0;
  }

  .notice {
    margin: 0;
    padding: 12px 14px;
    border-radius: 14px;
    background: var(--surface);
    color: var(--muted);
  }

  .results {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .result {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 64px;
    padding: 8px 0;
  }

  .result + .result {
    border-top: 1px solid var(--surface-strong);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .title {
    font-weight: 600;
    overflow-wrap: anywhere;
  }

  .sub {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    font-size: 0.8125rem;
    color: var(--muted);
    overflow-wrap: anywhere;
  }

  .add,
  .saved {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    border: 0;
    border-radius: 22px;
  }

  .add {
    background: var(--surface-strong);
    color: var(--fg);
  }

  .add:hover {
    background: var(--accent);
    color: var(--on-accent);
  }

  .add:disabled {
    opacity: 0.6;
    cursor: default;
  }

  .saved {
    background: transparent;
    color: var(--link);
  }

  .fallback {
    margin: 8px 0 0;
    text-align: center;
  }

  .fallback a {
    font-weight: 600;
    text-decoration: none;
  }

  .credit {
    padding-bottom: max(16px, env(safe-area-inset-bottom));
  }

  .spinner {
    width: 16px;
    height: 16px;
    border: 2px solid currentColor;
    border-right-color: transparent;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation: none;
    }
  }

  .linked,
  .hint {
    margin: 0;
    padding: 12px 14px;
    border-radius: 12px;
    background: var(--surface);
  }

  .hint {
    background: none;
    padding: 4px 0;
  }
</style>
