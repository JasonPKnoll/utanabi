<script lang="ts">
  import Sheet from "../kit/Sheet.svelte";
  import ReadingChoices from "../ReadingChoices.svelte";
  import { reading } from "../../lib/reading.svelte";
  import { settingsHref } from "../../lib/route";

  // The song's Reading sheet, from the Reading button in its player: your reading settings, the same as You ›
  // Reading, with a sample line. A change shows in the lyrics behind the sheet at once.
  let {
    englishSetup = null,
    onclose,
  }: {
    // When no model translates yet: "manage" when you can choose one, "ask" when an admin does.
    englishSetup?: "manage" | "ask" | null;
    onclose: () => void;
  } = $props();
</script>

<Sheet title="Reading" {onclose}>
  {#snippet children(close)}
    <div class="body">
      <ReadingChoices />
      {#if reading.value.english === "lines" && englishSetup}
        <p class="note">
          {#if englishSetup === "manage"}
            Lines need a translation model. <a href={settingsHref} onclick={close}>Set one up in Settings</a>.
          {:else}
            Lines need a translation model, which an admin chooses in Settings.
          {/if}
        </p>
      {/if}
      <p class="note">The same settings as You › Reading: change them here or there.</p>
    </div>
  {/snippet}
</Sheet>

<style>
  .body {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding-top: var(--space-3);
  }

  .note {
    margin: 0;
    font-size: var(--text-small);
    color: var(--muted);
  }

  .note a {
    color: var(--link);
  }
</style>
