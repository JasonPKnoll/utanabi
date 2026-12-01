<script lang="ts">
  import {
    Service as Accounts,
    type Member,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/accounts";
  import { AboutService } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
  import { Tools } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { account } from "../lib/account.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { invitesHref, memberHref, settingsHref, shortcutGuideHref, toolsHref } from "../lib/route";

  // For admins: everyone with an account on this server, each a tap away from what an admin can do about them
  // (AdminMember), and the server's own setup.
  let members = $state<Member[] | null>(null);
  let failure = $state<AppError | null>(null);
  let songTools = $state(false);
  let shortcutSet = $state<boolean | null>(null);
  let query = $state("");

  const me = $derived(account.me?.user ?? "");
  const suspended = $derived((members ?? []).filter((m) => m.suspended).length);
  const admins = $derived((members ?? []).filter((m) => m.admin).length);
  const shown = $derived((members ?? []).filter((m) => m.name.includes(query.trim().toLowerCase())));

  Accounts.Members()
    .then((list) => (members = list ?? []))
    .catch((err: unknown) => (failure = toAppError(err)));
  Tools.Available()
    .then((on) => (songTools = on))
    .catch(() => (songTools = false));
  AboutService.Info()
    .then((info) => (shortcutSet = info.shortcutLink !== ""))
    .catch(() => (shortcutSet = null));

  function day(ms: number): string {
    return new Date(ms).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
  }

  function count(n: number, one: string, many: string): string {
    return `${n} ${n === 1 ? one : many}`;
  }
</script>

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={settingsHref} aria-label="Back to settings">
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"><polyline points="15 18 9 12 15 6" /></svg
      >
    </a>
    <div class="topbar-title"><h1>Admin</h1></div>
  </header>

  <main>
    {#if failure?.code === "forbidden"}
      <p class="alert" role="alert">Only an admin can see this page.</p>
    {:else}
      <nav class="links" aria-label="Admin tools">
        <a class="button primary" href={invitesHref}>Manage invites</a>
        {#if songTools}
          <a class="button" href={toolsHref}>Song tools</a>
        {/if}
      </nav>

      {#if failure}
        <p class="alert" role="alert">{failure.message}</p>
      {/if}

      <section aria-labelledby="server">
        <h2 id="server">Server</h2>
        <a class="setting" href={shortcutGuideHref}>
          <span>
            <span class="label">Share-sheet shortcut</span>
            <span class="muted small">
              {shortcutSet === null
                ? "Put this server in the iPhone share sheet."
                : shortcutSet
                  ? "Set up: everyone sees Share to Utanabi in Settings."
                  : "Not set up yet. How to make it, step by step."}
            </span>
          </span>
          <svg
            class="chevron"
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"><polyline points="9 18 15 12 9 6" /></svg
          >
        </a>
      </section>

      <section aria-labelledby="people">
        <h2 id="people">People</h2>
        {#if members === null}
          <p class="muted">Loading…</p>
        {:else}
          <p class="muted small summary">
            {count(members.length, "account", "accounts")} · {count(admins, "admin", "admins")}{suspended > 0
              ? ` · ${suspended} suspended`
              : ""}. Admins are made, or unmade, only with the admin command on the server's machine.
          </p>
          {#if members.length > 6}
            <label class="find">
              <span class="visually-hidden">Find someone</span>
              <input
                type="search"
                placeholder="Find someone"
                autocomplete="off"
                spellcheck="false"
                bind:value={query}
              />
            </label>
          {/if}
          {#if shown.length === 0}
            <p class="muted">No one's name has “{query.trim()}” in it.</p>
          {/if}
          <ul class="people">
            {#each shown as m (m.id)}
              <li>
                <a class="person" class:off={m.suspended} href={memberHref(m.id)}>
                  <span class="who">
                    <span class="name">{m.name}</span>
                    {#if m.name === me}<span class="chip">You</span>{/if}
                    {#if m.admin}<span class="chip accent">Admin</span>{/if}
                    {#if m.beta}<span class="chip accent">Beta</span>{/if}
                    {#if m.suspended}<span class="chip danger">Suspended</span>{/if}
                  </span>
                  <span class="muted small">
                    {count(m.songs, "song", "songs")} · {m.lastSignIn > 0
                      ? `last signed in ${day(m.lastSignIn)}`
                      : `joined ${day(m.createdAt)}`}
                  </span>
                  <svg
                    class="chevron"
                    width="18"
                    height="18"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"><polyline points="9 18 15 12 9 6" /></svg
                  >
                </a>
              </li>
            {/each}
          </ul>
        {/if}
      </section>
    {/if}
  </main>
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 12px 0 max(32px, env(safe-area-inset-bottom));
  }

  p {
    margin: 0;
  }

  .links {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .links .button {
    flex: 1 1 160px;
  }

  h2 {
    margin: 0 0 8px;
    font-size: 0.8125rem;
    font-weight: 650;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .small {
    font-size: 0.875rem;
  }

  .summary {
    margin-bottom: 12px;
  }

  .find input {
    width: 100%;
    min-height: var(--tap);
    margin-bottom: 12px;
    padding: 0 12px;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
  }

  .people {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .person,
  .setting {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-height: var(--tap);
    padding: 14px 44px 14px 16px;
    border-radius: 16px;
    background: var(--surface);
    color: inherit;
    text-decoration: none;
  }

  .person:hover,
  .setting:hover {
    background: var(--surface-strong);
  }

  .setting > span {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .label {
    font-weight: 650;
  }

  .chevron {
    position: absolute;
    top: 50%;
    right: 16px;
    color: var(--muted);
    transform: translateY(-50%);
  }

  .person.off .name {
    color: var(--muted);
    text-decoration: line-through;
  }

  .who {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }

  .name {
    font-weight: 650;
    overflow-wrap: anywhere;
  }

  .chip.danger {
    color: var(--danger);
  }

  @media (min-width: 700px) {
    .people {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    }
  }
</style>
