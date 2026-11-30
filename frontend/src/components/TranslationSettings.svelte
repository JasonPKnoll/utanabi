<script lang="ts">
  import { toast } from "../lib/toasts.svelte";
  import { onDestroy } from "svelte";
  import {
    Service as Translations,
    type Status,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/translations";
  import { toAppError } from "../lib/errors";

  // Which model puts songs into English: the small one the app installs and runs here, a model server of your own,
  // or none. On a server only an admin changes it; everyone else sees what's in use.
  let { onServer }: { onServer: boolean } = $props();

  type Choice = "off" | "local" | "server";

  let status = $state<Status | null>(null);
  let choice = $state<Choice>("off");
  let note = $state<{ ok: boolean; text: string } | null>(null);
  let busy = $state(false);

  // A model server, as entered.
  let url = $state("");
  let model = $state("");
  let mode = $state<"song" | "line">("song");
  let key = $state("");
  let clearKey = $state(false);
  const id = $props.id();

  let poll: ReturnType<typeof setInterval> | undefined;
  onDestroy(() => clearInterval(poll));

  const here = $derived(onServer ? "on this server" : "on this device");

  async function refresh() {
    try {
      const s = await Translations.Status();
      const finished = status?.local.installing === true && !s.local.installing;
      status = s;
      if (s.local.installing) {
        poll ??= setInterval(() => void refresh(), 1000);
      } else {
        clearInterval(poll);
        poll = undefined;
      }
      // Once the model has come, it's what the choice was for.
      if (finished && s.local.installed && s.engine === "" && s.canManage) {
        await use("local");
      }
    } catch (err) {
      note = { ok: false, text: toAppError(err).message };
    }
  }

  void refresh().then(() => {
    if (status) {
      choice = status.engine === "" ? "off" : (status.engine as Choice);
      url = status.server.url;
      model = status.server.model;
      mode = status.server.mode === "line" ? "line" : "song";
    }
  });

  async function act(f: () => Promise<void>, done?: string) {
    busy = true;
    note = null;
    try {
      await f();
      await refresh();
      if (done) {
        toast.success(done);
      }
    } catch (err) {
      note = { ok: false, text: toAppError(err).message };
    } finally {
      busy = false;
    }
  }

  async function use(c: Choice) {
    if (c === "off") {
      await act(() => Translations.TurnOff(), "Translation is off.");
    } else if (c === "local") {
      await act(() => Translations.UseLocal(), "Songs are translated by the model " + here + ".");
    }
  }

  function choose(c: Choice) {
    choice = c;
    note = null;
    if (c === "off" && status?.engine !== "") {
      void use("off");
    }
    if (c === "local" && status?.local.installed && status.engine !== "local") {
      void use("local");
    }
  }

  function saveServer(event: SubmitEvent) {
    event.preventDefault();
    void act(
      async () => {
        await Translations.UseServer({ url, model, mode, key, clearKey });
        key = "";
        clearKey = false;
      },
      "The model server answered. Songs are translated with " + model.trim() + ".",
    );
  }

  const megabytes = (bytes: number) => Math.round(bytes / 1_000_000);
</script>

{#if status}
  <div class="card translation">
    <p class="small">
      Puts each line of a song into an English sentence. Turn on English under Reading aids to see it under the lyrics.
    </p>
    <p class="muted small" role="status">
      {status.available ? `Translating with ${status.model}.` : "Translation is off."}
    </p>

    {#if status.canManage}
      <fieldset class="choices">
        <legend class="visually-hidden">Translate with</legend>
        {#each [["off", "Off"], ["local", "Built-in"], ["server", "Server"]] as [value, label] (value)}
          <label class="choice" class:chosen={choice === value}>
            <input
              type="radio"
              name="{id}-engine"
              {value}
              checked={choice === value}
              disabled={busy}
              onchange={() => choose(value as Choice)}
            />
            {label}
          </label>
        {/each}
      </fieldset>

      {#if choice === "local"}
        {#if !status.local.supported}
          <p class="note" role="status">
            The translation model can't run {here}. Use a model server, such as Ollama on another computer.
          </p>
        {:else if status.local.installing}
          <div class="progress" aria-live="polite">
            <p class="small">
              Downloading the translation model… {megabytes(status.local.done)} of {megabytes(status.local.size)} MB
            </p>
            <progress max={status.local.size} value={status.local.done}></progress>
          </div>
        {:else if !status.local.installed}
          <p class="muted small">
            Downloads Liquid AI's LFM2 translation model and llama.cpp, which runs it, about {megabytes(
              status.local.size,
            )} MB, from their makers. It runs {here}, and lyrics never leave it. It's small, so its English is rough:
            right about half the time.
          </p>
          <button
            type="button"
            class="button primary"
            disabled={busy}
            onclick={() => act(() => Translations.InstallLocal())}
          >
            Install the translation model
          </button>
        {:else}
          <p class="small">LFM2-350M-ENJP-MT is installed {here}.</p>
          <button
            type="button"
            class="button danger"
            disabled={busy}
            onclick={() => act(() => Translations.RemoveLocal(), "The translation model is removed.")}
          >
            Remove the translation model
          </button>
        {/if}
        {#if status.local.error && !status.local.installing}
          <p class="alert" role="alert">{status.local.error}</p>
        {/if}
      {:else if choice === "server"}
        <form class="server" onsubmit={saveServer}>
          <p class="muted small">
            Any server that answers OpenAI-style chat requests: Ollama, LM Studio, llama.cpp's server, vLLM, or a hosted
            one. Lyrics are sent to it to be translated.
          </p>
          <label for="{id}-url">Address</label>
          <input
            id="{id}-url"
            type="url"
            inputmode="url"
            autocomplete="off"
            spellcheck="false"
            placeholder="http://localhost:11434/v1"
            bind:value={url}
            disabled={busy}
            required
          />
          <label for="{id}-model">Model</label>
          <input
            id="{id}-model"
            autocomplete="off"
            spellcheck="false"
            placeholder="qwen3:8b"
            bind:value={model}
            disabled={busy}
            required
          />
          <fieldset class="modes">
            <legend>Ask it</legend>
            <label class="radio">
              <input type="radio" name="{id}-mode" value="song" bind:group={mode} disabled={busy} />
              <span
                ><strong>A whole song at a time</strong> for a chat model: it reads the song for context and gives a literal
                and a natural translation of each line.</span
              >
            </label>
            <label class="radio">
              <input type="radio" name="{id}-mode" value="line" bind:group={mode} disabled={busy} />
              <span><strong>A line at a time</strong> for a translation model, such as LFM2-ENJP-MT.</span>
            </label>
          </fieldset>
          <label for="{id}-key">API key</label>
          <input
            id="{id}-key"
            type="password"
            autocomplete="off"
            spellcheck="false"
            placeholder={status.server.hasKey ? "Kept; leave empty to keep it" : "Only if the server needs one"}
            bind:value={key}
            disabled={busy || clearKey}
          />
          {#if status.server.hasKey}
            <label class="radio">
              <input type="checkbox" bind:checked={clearKey} disabled={busy} />
              <span>Forget the kept key</span>
            </label>
          {/if}
          <button type="submit" class="button primary" disabled={busy || url.trim() === "" || model.trim() === ""}>
            {busy ? "Checking…" : "Save and check"}
          </button>
        </form>
      {/if}
    {/if}

    {#if note}
      <p class:alert={!note.ok} class="note" role="status">{note.text}</p>
    {/if}
  </div>
{/if}

<style>
  .translation {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 16px;
  }

  p {
    margin: 0;
  }

  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  .choices {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 14px;
    background: var(--bg);
  }

  .choice {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: var(--tap);
    border-radius: 10px;
    color: var(--muted);
    font-weight: 600;
    text-align: center;
    cursor: pointer;
  }

  .choice.chosen {
    background: var(--surface-strong);
    color: var(--fg);
  }

  /* The segment radios are hidden but still focusable; their labels show the focus ring. */
  .choice input {
    position: absolute;
    opacity: 0;
    width: 1px;
    height: 1px;
  }

  .choice:has(input:focus-visible) {
    outline: 3px solid var(--link);
    outline-offset: 2px;
  }

  .server {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .server > label,
  .modes legend {
    font-size: 0.875rem;
    font-weight: 600;
  }

  .server input:not([type="radio"], [type="checkbox"]) {
    min-height: var(--tap);
    padding: 0 12px;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
  }

  .modes {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .radio {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    min-height: var(--tap);
    font-size: 0.875rem;
    cursor: pointer;
  }

  .radio input {
    flex: none;
    width: 20px;
    height: 20px;
    margin: 2px 0 0;
    accent-color: var(--link);
  }

  .progress {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  progress {
    width: 100%;
    height: 8px;
    accent-color: var(--link);
  }

  .button {
    flex: none;
  }
</style>
