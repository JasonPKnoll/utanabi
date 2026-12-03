<script lang="ts">
  import XIcon from "@lucide/svelte/icons/x";
  import type { Snippet } from "svelte";
  import type { RubyPart, Word } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import Sheet from "./Sheet.svelte";
  import WordDetails from "./WordDetails.svelte";

  // A word's details in a bottom sheet, the phone's way to show a tapped word (the desktop shows them in the song's
  // word pane). onsung sets how the word is sung, when that isn't how it's written; without it, the sheet only shows
  // the word. used is where its own meaning is from (WordDetails), and after is what the sheet shows under the word,
  // such as your progress on it.
  let {
    word,
    ruby,
    onclose,
    onsung,
    used,
    after,
  }: {
    word: Word;
    ruby: RubyPart[];
    onclose: () => void;
    onsung?: (reading: string) => Promise<void>;
    used?: string;
    after?: Snippet;
  } = $props();
</script>

<Sheet labelledby="word-sheet-title" {onclose}>
  {#snippet children(close)}
    <WordDetails {word} {ruby} {onsung} {used} headingId="word-sheet-title">
      {#snippet actions()}
        <button type="button" class="icon-button close" aria-label="Close" onclick={close}>
          <XIcon size={22} />
        </button>
      {/snippet}
    </WordDetails>
    {@render after?.()}
  {/snippet}
</Sheet>

<style>
  .close {
    border: 0;
    background: transparent;
  }
</style>
