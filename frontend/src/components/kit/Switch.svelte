<script lang="ts">
  // An on-off switch for a setting that takes effect at once. label names it for screen readers; put the visible
  // label beside it (a ListRow's label). checked is bindable.
  type Props = { checked?: boolean; label: string; disabled?: boolean; onchange?: (checked: boolean) => void };
  let { checked = $bindable(false), label, disabled = false, onchange }: Props = $props();

  function toggle() {
    checked = !checked;
    onchange?.(checked);
  }
</script>

<button
  type="button"
  role="switch"
  class="k-switch"
  aria-checked={checked}
  aria-label={label}
  {disabled}
  onclick={toggle}><span class="thumb"></span></button
>

<style>
  .k-switch {
    flex: none;
    box-sizing: border-box;
    display: flex;
    width: 52px;
    height: 32px;
    padding: 2px;
    border: 0;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    cursor: default;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .k-switch[aria-checked="true"] {
    justify-content: flex-end;
    background: var(--accent);
  }

  .thumb {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: #ffffff;
    box-shadow: 0 1px 3px rgb(0 0 0 / 30%);
  }

  .k-switch:disabled {
    opacity: 0.5;
  }

  :global(:root[data-interface="desktop"]) .k-switch {
    width: 40px;
    height: 24px;
  }

  :global(:root[data-interface="desktop"]) .thumb {
    width: 20px;
    height: 20px;
  }
</style>
