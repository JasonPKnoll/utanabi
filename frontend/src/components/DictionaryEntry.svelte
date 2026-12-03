<script lang="ts">
  import type { Entry, Example } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
  import { entryAsWord } from "../lib/dictionary.svelte";
  import type { PagedList } from "../lib/pagedList.svelte";
  import { rubyFor } from "../lib/wordList.svelte";
  import DictionaryCredit from "./DictionaryCredit.svelte";
  import SongLines from "./SongLines.svelte";
  import WordDetails from "./WordDetails.svelte";

  // A word's page in the dictionary, all JMdict says about it, drawn as the word sheet draws a word of a song
  // (WordDetails): the word with its furigana, reading, and romaji, the grammar points it stands for, every meaning,
  // and its other spellings and readings; then the lines of your songs that use it, and JMdict's credit. The phone's
  // word page and the desktop's pane both show it.
  let { entry, examples, headingId }: { entry: Entry; examples: PagedList<Example>; headingId: string } = $props();

  const word = $derived(entryAsWord(entry));
</script>

<div class="entry selectable">
  <WordDetails
    {word}
    ruby={rubyFor(entry.word, entry.reading)}
    {headingId}
    given={entry}
    spellings={entry.spellings ?? []}
    readings={entry.readings ?? []}
    points={entry.grammar ?? []}
  />
</div>
<SongLines {examples} id="{headingId}-lines" />
<DictionaryCredit attribution={entry.attribution} />

<style>
  .entry :global(header) {
    padding-top: 0;
  }
</style>
