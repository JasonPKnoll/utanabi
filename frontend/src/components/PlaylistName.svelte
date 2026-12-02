<script lang="ts">
  import Button from "./kit/Button.svelte";
  import Dialog from "./kit/Dialog.svelte";
  import Sheet from "./kit/Sheet.svelte";
  import { maxNameLength } from "../lib/playlists.svelte";

  // Asks for a playlist's name, to make one or to rename one: a dialog on the desktop (Enter saves, Escape cancels), a
  // sheet on the phone with the one button. onsave gets the name, trimmed, and resolves to whether it was saved; the
  // form stays open, as typed, when it wasn't.
  let {
    title,
    action,
    name = "",
    desktop = false,
    onsave,
    onclose,
  }: {
    title: string;
    action: string;
    name?: string;
    desktop?: boolean;
    onsave: (name: string) => Promise<boolean>;
    onclose: () => void;
  } = $props();

  const id = $props.id();
  // svelte-ignore state_referenced_locally
  let draft = $state(name);
  let busy = $state(false);
  let problem = $state("");

  async function save(): Promise<boolean> {
    const clean = draft.trim();
    if (clean === "") {
      problem = "Give it a name.";
      return false;
    }
    busy = true;
    try {
      return await onsave(clean);
    } finally {
      busy = false;
    }
  }
</script>

{#snippet field(autofocus: boolean)}
  <label class="field" for={id}>Name</label>
  <input
    {id}
    type="text"
    maxlength={maxNameLength}
    autocomplete="off"
    placeholder="Morning commute"
    data-autofocus={autofocus ? "" : undefined}
    bind:value={draft}
    oninput={() => (problem = "")}
    aria-invalid={problem !== ""}
    aria-describedby={problem ? `${id}-problem` : undefined}
  />
  {#if problem}<p class="problem" id="{id}-problem" role="alert">{problem}</p>{/if}
{/snippet}

{#if desktop}
  <Dialog
    {title}
    {action}
    {busy}
    onaction={() => {
      void save().then((saved) => saved && onclose());
    }}
    {onclose}
  >
    {@render field(true)}
  </Dialog>
{:else}
  <Sheet {title} {onclose}>
    {#snippet children(close)}
      <form
        class="sheet-form"
        onsubmit={(e) => {
          e.preventDefault();
          void save().then((saved) => saved && close());
        }}
      >
        {@render field(false)}
        <Button variant="primary" type="submit" wide disabled={busy}>{action}</Button>
      </form>
    {/snippet}
  </Sheet>
{/if}

<style>
  .field {
    display: block;
    margin: var(--space-2) 0 var(--space-1);
    color: var(--fg);
    font-size: var(--text-small);
    font-weight: 600;
  }

  input {
    box-sizing: border-box;
    width: 100%;
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
  }

  .problem {
    margin: var(--space-1) 0 0;
    color: var(--danger);
    font-size: var(--text-small);
  }

  .sheet-form {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    margin-top: var(--space-3);
  }

  .sheet-form .field {
    margin: 0;
  }
</style>
