<script lang="ts">
  import {
    Service as Study,
    type PinCount,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import Card from "../components/kit/Card.svelte";
  import ListRow from "../components/kit/ListRow.svelte";
  import { homeHref, pinnedHref } from "../lib/route";

  // Learn, the space for studying, as the phone's Learn tab opens it: for now a way to what's there to study, your
  // pinned lines and each song's study path. Today's review, your words, and the resources come with the full hub.
  let pins = $state<PinCount | null>(null);

  // Only a hint on the row, so a failure leaves it off: the Pinned screen says what went wrong.
  Study.PinCount()
    .then((c) => (pins = c))
    .catch(() => (pins = null));

  const pinnedHint = $derived(
    pins === null
      ? "Lines you pin from a song, to practise"
      : pins.pinned === 0
        ? "Nothing pinned yet: pin a line in Learn line by line"
        : pins.due > 0
          ? `${pins.due} of ${pins.pinned} to practise now`
          : `${pins.pinned} pinned, none to practise now`,
  );
</script>

<div class="screen">
  <main>
    <h1>Learn</h1>

    <h2 id="practise">Practise</h2>
    <Card flush labelledby="practise">
      <ListRow label="Pinned lines" hint={pinnedHint} href={pinnedHref} />
    </Card>

    <h2 id="songs">Songs</h2>
    <Card flush labelledby="songs">
      <ListRow
        label="Study a song"
        hint="Open a song in your library, then Learn line by line or Study words"
        href={homeHref}
      />
    </Card>
  </main>
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: calc(env(safe-area-inset-top) + var(--space-7)) 0 var(--space-5);
  }

  h1 {
    margin: 0 0 var(--space-3);
    font-size: var(--text-display);
    font-weight: 750;
    letter-spacing: var(--tracking-display);
    line-height: var(--leading-display);
  }

  h2 {
    margin: var(--space-3) 0 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }
</style>
