<script lang="ts" generics="T extends string">
  // A choice of a few options, only one of which can be on: a radio group drawn as a row of segments. The arrow keys
  // move the choice, as in any radio group. value is bindable.
  type Option = { value: T; label: string };
  type Props = { options: Option[]; value: T; label: string; onchange?: (value: T) => void };
  let { options, value = $bindable(), label, onchange }: Props = $props();

  function choose(next: T) {
    value = next;
    onchange?.(next);
  }

  function onkeydown(event: KeyboardEvent) {
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
    if (step === undefined) {
      return;
    }
    event.preventDefault();
    const at = options.findIndex((o) => o.value === value);
    const next = options[(at + step + options.length) % options.length];
    if (next) {
      choose(next.value);
      const group = event.currentTarget as HTMLElement;
      (group.querySelector(`[data-value="${next.value}"]`) as HTMLElement | null)?.focus();
    }
  }
</script>

<div class="k-segmented" role="radiogroup" aria-label={label} tabindex="-1" {onkeydown}>
  {#each options as option (option.value)}
    <button
      type="button"
      role="radio"
      aria-checked={option.value === value}
      tabindex={option.value === value ? 0 : -1}
      data-value={option.value}
      onclick={() => choose(option.value)}>{option.label}</button
    >
  {/each}
</div>

<style>
  .k-segmented {
    display: grid;
    grid-auto-columns: minmax(0, 1fr);
    grid-auto-flow: column;
    gap: var(--space-1);
    padding: var(--space-1);
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    user-select: none;
  }

  button {
    min-height: 36px;
    padding: 0 var(--space-3);
    border: 1px solid transparent;
    border-radius: calc(var(--radius-control) - 4px);
    background: transparent;
    color: var(--muted);
    font: inherit;
    font-size: var(--text-small);
    font-weight: 600;
    cursor: default;
    transition: background var(--duration-quick) var(--ease-out);
  }

  button[aria-checked="true"] {
    border-color: var(--hairline);
    background: var(--bg);
    color: var(--fg);
  }

  :global(:root[data-interface="desktop"]) button {
    min-height: 24px;
  }
</style>
