<script lang="ts">
  import type { Example, Point } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
  import { kindLabel, related } from "../lib/grammar.svelte";
  import type { PagedList } from "../lib/pagedList.svelte";
  import { grammarPointHref } from "../lib/route";
  import GrammarExplanation from "./GrammarExplanation.svelte";
  import SongLines from "./SongLines.svelte";

  // A grammar point of the guide, all there is to say about it under its title: its pattern, what it means, the
  // explanation with its examples, how a conjugation is formed, its other forms (teru for teiru), and the lines of your
  // songs that use it, each opening the song at that line. The phone's point page and the desktop's pane both show it,
  // under a title of their own.
  let { point, points, examples }: { point: Point; points: readonly Point[]; examples: PagedList<Example> } = $props();

  const forms = $derived(related(points, point));
</script>

<p class="pattern selectable" lang="ja">{point.pattern}</p>
<p class="kind">{kindLabel(point.kind)}</p>
<p class="meaning selectable">{point.meaning}</p>

<section aria-labelledby="explanation-{point.id}">
  <h3 id="explanation-{point.id}">How it's used</h3>
  <GrammarExplanation explanation={point.explanation} />
</section>

{#if point.formation}
  <section aria-labelledby="formation-{point.id}">
    <h3 id="formation-{point.id}">How it's formed</h3>
    <p class="formation selectable">{point.formation}</p>
  </section>
{/if}

{#if forms.standard}
  <section aria-labelledby="standard-{point.id}">
    <h3 id="standard-{point.id}">Standard form</h3>
    <ul class="forms">
      <li>
        <a href={grammarPointHref(forms.standard.id)}
          ><span lang="ja">{forms.standard.pattern}</span> {forms.standard.title}</a
        >
      </li>
    </ul>
  </section>
{/if}

{#if forms.others.length > 0}
  <section aria-labelledby="forms-{point.id}">
    <h3 id="forms-{point.id}">Other forms</h3>
    <ul class="forms">
      {#each forms.others as other (other.id)}
        <li>
          <a href={grammarPointHref(other.id)}><span lang="ja">{other.pattern}</span> {other.title}</a>
        </li>
      {/each}
    </ul>
  </section>
{/if}

<SongLines {examples} id="examples-{point.id}" />

<style>
  .pattern {
    margin: 0;
    font-size: calc(var(--text-display) * 1.25);
    font-weight: 700;
    line-height: var(--leading-display);
    overflow-wrap: anywhere;
  }

  .kind {
    margin: var(--space-1) 0 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .meaning {
    margin: var(--space-3) 0 0;
    font-size: var(--text-body);
    font-weight: 600;
    line-height: var(--leading-body);
  }

  section {
    margin-top: var(--space-5);
  }

  h3 {
    margin: 0 0 var(--space-2);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .formation {
    margin: 0;
    line-height: var(--leading-body);
  }

  .forms {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .forms a {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--tap);
    color: var(--link);
    font-weight: 600;
    text-decoration: none;
  }

  .forms a:hover {
    color: var(--link-strong);
  }
</style>
