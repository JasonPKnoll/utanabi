<script lang="ts">
  import LinkIcon from "@lucide/svelte/icons/link";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import SkipBackIcon from "@lucide/svelte/icons/skip-back";
  import SkipForwardIcon from "@lucide/svelte/icons/skip-forward";
  import TimerIcon from "@lucide/svelte/icons/timer";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import type { Snippet } from "svelte";
  import Segmented from "../kit/Segmented.svelte";
  import Sheet from "../kit/Sheet.svelte";
  import Switch from "../kit/Switch.svelte";
  import ThemePicker from "../ThemePicker.svelte";
  import type { Player } from "../../lib/players";

  // The phone song view's More sheet: what's changed now and then, out of the lyrics' way. The previous and next song
  // in the list the song was opened from, and Autoplay, since the player's row is full; then adding the song to a
  // playlist, what it plays along with (when there's a choice), its word timing, the app's theme, where the lyrics
  // came from, and deleting the song (at once, with Undo in a toast). How it reads is the Reading sheet's.
  let {
    source,
    deleting,
    players = [],
    player = null,
    onplayer,
    playerActions = [],
    onplaylist,
    ondelete,
    onclose,
    timing,
    queueName = "",
    previousSong = "",
    nextSong = "",
    onsong,
    autoplay = true,
    onautoplay,
  }: {
    source: string;
    deleting: boolean;
    players?: Player[];
    player?: Player | null;
    onplayer?: (player: Player) => void;
    // The player's own actions, such as its lyrics timing and choosing the video, each opening a sheet of its own.
    playerActions?: { label: string; run: () => void }[];
    // Opens the playlist picker, a sheet of its own, once this one has closed.
    onplaylist: () => void;
    ondelete: () => void;
    onclose: () => void;
    // The song's word timing, given the sheet's close, for actions that leave the sheet.
    timing?: Snippet<[() => void]>;
    // The list the song was opened from ("" when none), the songs either side of it there by title, and opening one.
    queueName?: string;
    previousSong?: string;
    nextSong?: string;
    onsong?: (by: 1 | -1) => void;
    // Whether the next song plays when one ends, and switching it.
    autoplay?: boolean;
    onautoplay?: (on: boolean) => void;
  } = $props();

  const playerNames: Record<Player, string> = { spotify: "Spotify", youtube: "YouTube" };
  const steps = $derived([
    { by: -1 as const, label: "Previous song", title: previousSong, Icon: SkipBackIcon },
    { by: 1 as const, label: "Next song", title: nextSong, Icon: SkipForwardIcon },
  ]);
</script>

<Sheet title="More" {onclose}>
  {#snippet children(close)}
    <div class="body">
      <!-- What plays next: the songs either side of this one in the list it was opened from, and autoplay. -->
      <section class="group" aria-labelledby="more-queue">
        <h3 id="more-queue">{queueName ? `Playing from ${queueName}` : "Playback"}</h3>
        {#each steps as step (step.by)}
          {#if step.title}
            <button
              type="button"
              class="row"
              onclick={() => {
                close();
                onsong?.(step.by);
              }}
            >
              <step.Icon size={22} />
              <span class="song-step">
                <span>{step.label}</span>
                <span class="song-title">{step.title}</span>
              </span>
            </button>
          {/if}
        {/each}
        <div class="switch-row">
          <span class="switch-text">
            <span class="switch-label">Autoplay</span>
            <span class="switch-hint">Play the next song in the list when one ends</span>
          </span>
          <Switch label="Autoplay" checked={autoplay} onchange={(on) => onautoplay?.(on)} />
        </div>
      </section>

      <button
        type="button"
        class="row"
        aria-haspopup="dialog"
        onclick={() => {
          close();
          onplaylist();
        }}
      >
        <ListPlusIcon size={22} />
        <span>Add to playlist</span>
      </button>

      {#each playerActions as action (action.label)}
        <button
          type="button"
          class="row"
          aria-haspopup="dialog"
          onclick={() => {
            close();
            action.run();
          }}
        >
          {#if action.label === "Lyrics timing"}<TimerIcon size={22} />{:else}<LinkIcon size={22} />{/if}
          <span>{action.label}</span>
        </button>
      {/each}

      {#if players.length > 1 && player}
        <section class="group" aria-labelledby="more-player">
          <h3 id="more-player">Play along with</h3>
          <Segmented
            label="Play along with"
            options={players.map((p) => ({ value: p, label: playerNames[p] }))}
            value={player}
            onchange={(p: Player) => onplayer?.(p)}
          />
        </section>
      {/if}

      {#if timing}
        <section class="group" aria-labelledby="more-timing">
          <h3 id="more-timing">Word timing</h3>
          {@render timing(close)}
        </section>
      {/if}

      <section class="group" aria-labelledby="more-theme">
        <h3 id="more-theme">Theme</h3>
        <ThemePicker />
      </section>

      {#if source}
        <p class="source">Lyrics from {source}</p>
      {/if}

      <button type="button" class="row delete" onclick={ondelete} disabled={deleting}>
        <Trash2Icon size={22} />
        <span>{deleting ? "Deleting…" : "Delete song"}</span>
      </button>
    </div>
  {/snippet}
</Sheet>

<style>
  .body {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    padding-top: var(--space-3);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    min-height: 52px;
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-weight: 600;
    text-align: left;
  }

  .row:disabled {
    opacity: 0.6;
  }

  .delete {
    justify-content: center;
    color: var(--danger);
  }

  .group {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  h3 {
    margin: 0;
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--muted);
  }

  .song-step,
  .switch-text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .song-title,
  .switch-hint {
    overflow: hidden;
    font-size: var(--text-small);
    font-weight: 400;
    color: var(--muted);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .switch-hint {
    white-space: normal;
  }

  .switch-row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 52px;
  }

  .switch-label {
    font-weight: 600;
  }

  .source {
    margin: 0;
    font-size: var(--text-small);
    color: var(--muted);
  }
</style>
