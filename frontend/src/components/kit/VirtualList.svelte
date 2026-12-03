<script lang="ts" generics="T">
  import { untrack, type Snippet } from "svelte";

  import { rowOffsets, visibleRange } from "../../lib/virtual";
  import Skeleton from "./Skeleton.svelte";

  // A long list that draws only the rows in view, and a few either side, so 10,000 rows scroll as smoothly as 10. It
  // scrolls in its own box, which fills its parent's height: give the parent one. Rows are rowHeight tall, exactly
  // when fixed, or as an estimate until each is drawn and measured. Near the end it calls loadMore, once for each
  // set of rows (after a failure it waits for the screen's Try again), and shows a skeleton while more come. With
  // lib/pagedList.svelte.ts, pass its items, hasMore, loadingMore, matched (as count), and loadMore.
  //
  // As a grid (a desktop table), the box is the ARIA grid: head is its row of column headers, kept in view at the top
  // as the rows scroll, and row draws each row itself (role="row", with aria-rowindex index + 2, the header row being
  // 1). The box keeps the focus, and the screen points aria-activedescendant at the row the keyboard is on, moving it
  // into view with scrollToIndex.
  //
  // With page, it scrolls with the page instead of in a box of its own, for a phone screen whose list runs on under
  // its title and filters, which scroll away with it so the rows get the room. It then has no head.
  type Props = {
    items: readonly T[];
    row: Snippet<[T, number]>;
    label: string;
    rowHeight?: number;
    fixed?: boolean;
    key?: (item: T, index: number) => unknown;
    // The whole list's size, read or not, for screen readers: the server's count of what matches.
    count?: number;
    hasMore?: boolean;
    loadingMore?: boolean;
    loadMore?: () => unknown;
    // How many rows from the end it starts reading more, and how many rows past the view it draws.
    threshold?: number;
    overscan?: number;
    grid?: boolean;
    head?: Snippet;
    multiselectable?: boolean;
    activedescendant?: string;
    onkeydown?: (event: KeyboardEvent) => void;
    page?: boolean;
  };
  let {
    items,
    row,
    label,
    rowHeight = 52,
    fixed = false,
    key = (_item: T, index: number) => index,
    count,
    hasMore = false,
    loadingMore = false,
    loadMore,
    threshold = 10,
    overscan = 6,
    grid = false,
    head,
    multiselectable,
    activedescendant,
    onkeydown,
    page = false,
  }: Props = $props();

  let box: HTMLDivElement | undefined = $state();
  let top = $state(0);
  let boxHeight = $state(0);
  // Scrolling with the page: how tall the window is.
  let pageHeight = $state(0);
  const height = $derived(page ? pageHeight : boxHeight);
  // The header row's height, which the rows start under.
  let headHeight = $state(0);

  // Each drawn row's measured height, by index. Not state: measuring many rows at once bumps version once.
  let measured: Record<number, number> = {};
  let version = $state(0);
  let observer: ResizeObserver | undefined;

  const offsets = $derived.by(() => {
    void version;
    return rowOffsets(items.length, rowHeight, (i) => (fixed ? undefined : measured[i]));
  });
  const range = $derived(visibleRange(offsets, Math.max(0, top - headHeight), height || rowHeight * 12, overscan));
  const shown = $derived(items.slice(range.start, range.end));

  // Scrolling with the page, the list's view is the part of it inside the window.
  function measurePage() {
    if (page && box) {
      top = Math.max(0, -box.getBoundingClientRect().top);
      pageHeight = window.innerHeight;
    }
  }

  $effect(() => {
    if (!page) {
      return;
    }
    measurePage();
    window.addEventListener("scroll", measurePage, { passive: true });
    window.addEventListener("resize", measurePage, { passive: true });
    return () => {
      window.removeEventListener("scroll", measurePage);
      window.removeEventListener("resize", measurePage);
    };
  });

  // Scrolls just enough to show the row at index, under the header row.
  export function scrollToIndex(index: number) {
    const start = offsets[index];
    const end = offsets[index + 1];
    if (!box || start === undefined || end === undefined) {
      return;
    }
    if (page) {
      const at = box.getBoundingClientRect().top;
      if (at + start < 0) {
        window.scrollBy(0, at + start);
      } else if (at + end > window.innerHeight) {
        window.scrollBy(0, at + end - window.innerHeight);
      }
      return;
    }
    if (start < box.scrollTop) {
      box.scrollTop = start;
    } else if (end + headHeight > box.scrollTop + box.clientHeight) {
      box.scrollTop = end + headHeight - box.clientHeight;
    }
  }

  export function focus() {
    box?.focus();
  }

  function observe(node: HTMLElement) {
    if (fixed) {
      return;
    }
    observer ??= new ResizeObserver((entries) => {
      let changed = false;
      for (const entry of entries) {
        const el = entry.target as HTMLElement;
        const index = Number(el.dataset.index);
        const h = entry.borderBoxSize?.[0]?.blockSize ?? el.offsetHeight;
        if (h > 0 && measured[index] !== h) {
          measured[index] = h;
          changed = true;
        }
      }
      if (changed) {
        version++;
      }
    });
    observer.observe(node);
    return () => observer?.unobserve(node);
  }

  $effect(() => () => observer?.disconnect());

  // A new first page (a new search or sort) starts at the top, measured afresh.
  let first: T | undefined;
  $effect(() => {
    const head = items[0];
    if (head === first) {
      return;
    }
    first = head;
    untrack(() => {
      measured = {};
      version++;
      if (page) {
        measurePage();
        return;
      }
      top = 0;
      if (box) {
        box.scrollTop = 0;
      }
    });
  });

  // Read more near the end, once for each set of rows: a failed read leaves the rows as they were, and isn't tried
  // again until the screen's Try again reads them, or the rows change.
  let askedFor: readonly T[] | undefined;
  $effect(() => {
    if (!loadMore || !hasMore || loadingMore || items.length === 0 || askedFor === items) {
      return;
    }
    if (range.end >= items.length - threshold) {
      askedFor = items;
      untrack(loadMore);
    }
  });
</script>

<!-- A scrolling box takes focus, so it scrolls from the keyboard too. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
  class="k-virtual"
  class:grid
  class:page
  role={grid ? "grid" : "region"}
  aria-label={label}
  aria-rowcount={grid ? (count ?? items.length) + (head ? 1 : 0) : undefined}
  aria-multiselectable={grid ? multiselectable : undefined}
  aria-activedescendant={grid ? activedescendant : undefined}
  tabindex={page ? undefined : 0}
  bind:this={box}
  bind:clientHeight={boxHeight}
  onscroll={() => {
    if (!page) {
      top = box?.scrollTop ?? 0;
    }
  }}
  {onkeydown}
>
  {#if head}
    <div class="head" role="rowgroup" bind:offsetHeight={headHeight}>{@render head()}</div>
  {/if}
  <div class="space" role={grid ? "rowgroup" : "list"} style:height="{offsets.at(-1) ?? 0}px">
    <div class="window" style:transform="translateY({offsets[range.start] ?? 0}px)">
      {#each shown as item, i (key(item, range.start + i))}
        {#if grid}
          <div
            class="row"
            data-index={range.start + i}
            style:height={fixed ? `${rowHeight}px` : undefined}
            {@attach observe}
          >
            {@render row(item, range.start + i)}
          </div>
        {:else}
          <div
            class="row"
            role="listitem"
            aria-setsize={count ?? items.length}
            aria-posinset={range.start + i + 1}
            data-index={range.start + i}
            style:height={fixed ? `${rowHeight}px` : undefined}
            {@attach observe}
          >
            {@render row(item, range.start + i)}
          </div>
        {/if}
      {/each}
    </div>
  </div>
  {#if loadingMore}
    <div class="more" role="status">
      <span class="visually-hidden">Loading more</span>
      <Skeleton rows={2} />
    </div>
  {/if}
</div>

<style>
  .k-virtual {
    box-sizing: border-box;
    height: 100%;
    overflow-y: auto;
    overscroll-behavior: contain;
  }

  .k-virtual.page {
    height: auto;
    overflow: visible;
  }

  .k-virtual:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  /* In a table the rows show where the focus is, so the box rings itself inside its edge. */
  .k-virtual.grid:focus-visible {
    outline-offset: -2px;
  }

  .head {
    position: sticky;
    top: 0;
    z-index: 1;
    background: var(--k-virtual-head-bg, var(--bg));
  }

  .space {
    position: relative;
  }

  .window {
    position: absolute;
    inset: 0 0 auto;
  }

  .row {
    box-sizing: border-box;
    overflow: hidden;
  }

  .more {
    padding: 0 var(--space-4);
  }
</style>
