<script lang="ts">
  import { toast } from "../lib/toasts.svelte";
  import { onDestroy } from "svelte";
  import {
    Service as Translations,
    type Status,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/translations";
  import { toAppError } from "../lib/errors";
  import TranslationServiceForm from "./TranslationServiceForm.svelte";

  // Which model puts songs into English: the small one the app installs and runs here, a translation service with a
  // key (DeepL, or a hosted AI model), a model server of your own, or none. On a server only an admin changes what
  // translates for everyone, and anyone can choose a service of their own, with their own key, for their own songs.
  let { onServer }: { onServer: boolean } = $props();

  // "off", "local", "server", or a service's ID.
  type Choice = string;

  let status = $state<Status | null>(null);
  let choice = $state<Choice>("off");
  // Your own service on a server: a service's ID, or "" for what the server uses.
  let ownChoice = $state("");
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
  const services = $derived(status?.services ?? []);
  const sharedService = $derived(services.find((s) => s.id === choice));
  const ownService = $derived(services.find((s) => s.id === ownChoice));
  const nameOf = (id: string) => services.find((s) => s.id === id)?.name ?? id;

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
      const shared = status.shared;
      choice = shared.engine === "" ? "off" : shared.engine === "service" ? shared.service : shared.engine;
      ownChoice = status.own.service;
      if (shared.engine === "server") {
        url = shared.url;
        model = shared.model;
        mode = shared.mode === "line" ? "line" : "song";
      }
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
    if (c === "off" && status?.shared.engine !== "") {
      void use("off");
    }
    if (c === "local" && status?.local.installed && status.shared.engine !== "local") {
      void use("local");
    }
  }

  // Saves a service, for everyone or as your own, once it answers. True when it's kept.
  async function saveService(own: boolean, settings: { service: string; model: string; key: string }) {
    let ok = false;
    const name = nameOf(settings.service);
    await act(
      async () => {
        await (own ? Translations.ChooseOwn(settings) : Translations.UseService(settings));
        ok = true;
      },
      own
        ? `${name} answered. Your songs are translated with it, with your key.`
        : `${name} answered. Songs are translated with it.`,
    );
    return ok;
  }

  function forgetOwn() {
    void act(async () => {
      await Translations.ForgetOwn();
      ownChoice = "";
    }, "Your key is deleted. Your songs are translated with what this server uses.");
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
      {#if !status.available}
        Translation is off.
      {:else if status.yours}
        Translating your songs with {status.model}, with your own key.
      {:else}
        Translating with {status.model}.
      {/if}
    </p>

    {#if status.canChoose}
      <section class="part" aria-labelledby="{id}-own">
        <h3 id="{id}-own">Your own service</h3>
        <p class="muted small">
          Translate your songs with your own key for a translation service. The key is sealed on this server and never
          shown again, to you, to admins, or to anyone else. The lyrics you translate are sent to that service.
        </p>
        <label for="{id}-own-choice">Translate my songs with</label>
        <select id="{id}-own-choice" bind:value={ownChoice} disabled={busy}>
          <option value="">What this server uses</option>
          {#each services as svc (svc.id)}
            <option value={svc.id}>{svc.name}</option>
          {/each}
        </select>
        {#if ownService}
          {#key ownService.id}
            <TranslationServiceForm
              service={ownService}
              own={true}
              hasKey={status.own.service === ownService.id && status.own.hasKey}
              keptModel={status.own.service === ownService.id ? status.own.model : ""}
              {busy}
              onsave={(settings) => saveService(true, settings)}
            />
          {/key}
        {/if}
        {#if status.own.service}
          <button type="button" class="button danger" disabled={busy} onclick={forgetOwn}>
            Delete my {nameOf(status.own.service)} key
          </button>
        {/if}
      </section>
    {/if}

    {#if status.canManage}
      {#if status.canChoose}
        <h3 id="{id}-shared">For everyone on this server</h3>
        <p class="muted small">
          What translates the songs of everyone without a service of their own. Keys entered here are never shown again
          either.
        </p>
      {/if}
      <label for="{id}-choice">Translate with</label>
      <select id="{id}-choice" value={choice} disabled={busy} onchange={(e) => choose(e.currentTarget.value)}>
        <option value="off">Off</option>
        <option value="local">The built-in model, {here}</option>
        <optgroup label="A service, with a key">
          {#each services as svc (svc.id)}
            <option value={svc.id}>{svc.name}</option>
          {/each}
        </optgroup>
        <option value="server">A model server of your own</option>
      </select>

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
      {:else if sharedService}
        <p class="muted small">
          {sharedService.models
            ? `Lyrics are sent to ${sharedService.name} and translated by the model you choose, a whole song at a time, which uses your account's credit.`
            : `Lyrics are sent to ${sharedService.name} and translated a line at a time, which counts toward your account's characters.`}
        </p>
        {#key sharedService.id}
          <TranslationServiceForm
            service={sharedService}
            own={false}
            hasKey={status.shared.engine === "service" &&
              status.shared.service === sharedService.id &&
              status.shared.hasKey}
            keptModel={status.shared.service === sharedService.id ? status.shared.model : ""}
            {busy}
            onsave={(settings) => saveService(false, settings)}
          />
        {/key}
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
            placeholder={status.shared.hasKey ? "Kept; leave empty to keep it" : "Only if the server needs one"}
            bind:value={key}
            disabled={busy || clearKey}
          />
          {#if status.shared.hasKey}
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
    {:else if status.canChoose}
      <p class="muted small">
        {status.shared.engine === ""
          ? "This server translates no one's songs: only a service of your own will."
          : `Everyone without a service of their own is translated with ${status.shared.engine === "service" && !status.shared.model ? nameOf(status.shared.service) : status.shared.model || "the built-in model"}.`}
      </p>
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

  .part {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--border);
  }

  h3 {
    margin: 0;
    font-size: 1rem;
  }

  .translation > label,
  .part > label {
    font-size: 0.875rem;
    font-weight: 600;
  }

  select {
    min-height: var(--tap);
    padding: 0 12px;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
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
