<script lang="ts">
  import {
    Service as Translations,
    type ServiceInfo,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/translations";
  import { toAppError } from "../lib/errors";

  // A translation service's key and model, for your own service (own) or for everyone. The key is only ever sent:
  // the app never gives one back, so a kept key shows as kept, never as itself. Models are listed by the service, with
  // the key entered or the one kept.
  let {
    service,
    own,
    hasKey,
    keptModel,
    busy,
    onsave,
  }: {
    service: ServiceInfo;
    own: boolean;
    hasKey: boolean;
    keptModel: string;
    busy: boolean;
    onsave: (settings: { service: string; model: string; key: string }) => Promise<boolean>;
  } = $props();

  const id = $props.id();
  let key = $state("");
  // svelte-ignore state_referenced_locally
  let model = $state(keptModel);
  let models = $state<string[] | null>(null);
  let finding = $state(false);
  let problem = $state("");

  const canFind = $derived(key.trim() !== "" || hasKey);
  const ready = $derived((key.trim() !== "" || hasKey) && (!service.models || model.trim() !== ""));

  async function findModels() {
    finding = true;
    problem = "";
    try {
      models = (await Translations.ServiceModels({ service: service.id, key: key.trim(), own })) ?? [];
      if (models.length === 0) {
        problem = `${service.name} listed no models for this key. Type the model's name instead.`;
      } else if (!models.includes(model)) {
        model = "";
      }
    } catch (err) {
      problem = toAppError(err).message;
    } finally {
      finding = false;
    }
  }

  // With a key kept already, its models are listed straight away.
  $effect(() => {
    if (service.models && hasKey && models === null) {
      void findModels();
    }
  });

  async function save(event: SubmitEvent) {
    event.preventDefault();
    problem = "";
    if (await onsave({ service: service.id, model: service.models ? model.trim() : "", key: key.trim() })) {
      key = "";
    }
  }
</script>

<form class="service" onsubmit={save}>
  {#if service.keyUrl}
    <a class="small" href={service.keyUrl} target="_blank" rel="noopener noreferrer">Get a key from {service.name}</a>
  {/if}
  <p class="muted small">
    {service.models
      ? `Make a key just for Utanabi, with a spending limit on it if ${service.name} offers one, so a key that ever leaks can't cost much.`
      : `Make a key just for Utanabi. A free ${service.name} account stops at its monthly limit, so a key that ever leaks can't cost anything.`}
  </p>
  <label for="{id}-key">{own ? "Your" : "The"} {service.name} key</label>
  <input
    id="{id}-key"
    type="password"
    autocomplete="off"
    spellcheck="false"
    placeholder={hasKey ? "Kept; leave empty to keep it" : "Paste the key"}
    bind:value={key}
    disabled={busy}
  />
  {#if service.models}
    <label for="{id}-model">Model</label>
    {#if models && models.length > 0}
      <select id="{id}-model" bind:value={model} disabled={busy || finding} required>
        <option value="" disabled>Choose a model</option>
        {#each models as m (m)}
          <option value={m}>{m}</option>
        {/each}
      </select>
    {:else}
      <input
        id="{id}-model"
        autocomplete="off"
        spellcheck="false"
        placeholder={finding ? "Finding its models…" : "Find its models, or type one"}
        bind:value={model}
        disabled={busy || finding}
      />
    {/if}
    <button type="button" class="button" disabled={busy || finding || !canFind} onclick={() => void findModels()}>
      {finding ? "Finding models…" : models ? "Find models again" : "Find its models"}
    </button>
  {/if}
  {#if problem}
    <p class="alert small" role="alert">{problem}</p>
  {/if}
  <button type="submit" class="button primary" disabled={busy || finding || !ready}>
    {busy ? "Checking…" : "Save and check"}
  </button>
</form>

<style>
  .service {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .service > label {
    font-size: 0.875rem;
    font-weight: 600;
  }

  a {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    color: var(--link);
  }

  .small {
    font-size: 0.875rem;
  }

  p {
    margin: 0;
  }

  input,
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

  .button {
    flex: none;
  }
</style>
