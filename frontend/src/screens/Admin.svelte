<script lang="ts">
  import { toast, toastError } from "../lib/toasts.svelte";
  import {
    Service as Accounts,
    type Member,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/accounts";
  import { Tools } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { account } from "../lib/account.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { invitesHref, settingsHref, toolsHref } from "../lib/route";

  // For admins: everyone with an account on this server, and what an admin can do about each one. Put someone on the
  // beta or take them off, sign them out everywhere (after a lost phone, say), or suspend them, so they can't sign in
  // until they're restored; their songs and progress are kept. Other admins are left to the admin command on the
  // server's machine, so a stolen admin session can't lock the real admins out.
  let members = $state<Member[] | null>(null);
  let failure = $state<AppError | null>(null);
  let busy = $state<number | null>(null);
  // The account whose suspension is waiting to be confirmed.
  let confirming = $state<number | null>(null);
  let songTools = $state(false);
  let query = $state("");

  const me = $derived(account.me?.user ?? "");
  const suspended = $derived((members ?? []).filter((m) => m.suspended).length);
  const admins = $derived((members ?? []).filter((m) => m.admin).length);
  const shown = $derived((members ?? []).filter((m) => m.name.includes(query.trim().toLowerCase())));

  function load() {
    Accounts.Members()
      .then((list) => (members = list ?? []))
      .catch((err: unknown) => (failure = toAppError(err)));
  }
  load();
  Tools.Available()
    .then((on) => (songTools = on))
    .catch(() => (songTools = false));

  async function act(m: Member, f: () => Promise<unknown>, done: string) {
    busy = m.id;
    try {
      await f();
      toast.success(done);
      load();
    } catch (err) {
      toastError(err);
    } finally {
      busy = null;
      confirming = null;
    }
  }

  async function signOut(m: Member) {
    busy = m.id;
    try {
      const n = await Accounts.SignOutEverywhere(m.id);
      if (m.name === me) {
        // That was this session too.
        window.location.reload();
        return;
      }
      toast.success(n === 1 ? `${m.name} is signed out of 1 session.` : `${m.name} is signed out of ${n} sessions.`);
      load();
    } catch (err) {
      toastError(err);
    } finally {
      busy = null;
    }
  }

  function day(ms: number): string {
    return new Date(ms).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
  }

  function count(n: number, one: string, many: string): string {
    return `${n} ${n === 1 ? one : many}`;
  }

  // Another admin's account: left to the admin command.
  const otherAdmin = (m: Member) => m.admin && m.name !== me;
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
              <li class="person" class:off={m.suspended}>
                <div class="who">
                  <span class="name">{m.name}</span>
                  {#if m.name === me}<span class="chip">You</span>{/if}
                  {#if m.admin}<span class="chip accent">Admin</span>{/if}
                  {#if m.beta}<span class="chip accent">Beta</span>{/if}
                  {#if m.suspended}<span class="chip danger">Suspended</span>{/if}
                </div>
                <p class="muted small">
                  Joined {day(m.createdAt)} · {m.lastSignIn > 0
                    ? `last signed in ${day(m.lastSignIn)}`
                    : "hasn't signed in again since"}
                </p>
                <p class="muted small">
                  {count(m.songs, "song", "songs")} · {count(m.passkeys, "passkey", "passkeys")} · {count(
                    m.sessions,
                    "session",
                    "sessions",
                  )} open
                </p>

                {#if confirming === m.id}
                  <div class="confirm" role="group" aria-label="Suspend {m.name}?">
                    <p class="small">
                      Suspend {m.name}? They're signed out now and can't sign in until restored. Their songs and
                      progress are kept.
                    </p>
                    <div class="row">
                      <button
                        type="button"
                        class="button danger"
                        disabled={busy !== null}
                        onclick={() => act(m, () => Accounts.Suspend(m.id), `${m.name} is suspended.`)}
                      >
                        Suspend {m.name}
                      </button>
                      <button type="button" class="button" onclick={() => (confirming = null)}>Cancel</button>
                    </div>
                  </div>
                {:else}
                  <div class="row">
                    <button
                      type="button"
                      class="button"
                      aria-pressed={m.beta}
                      disabled={busy !== null}
                      onclick={() =>
                        act(
                          m,
                          () => Accounts.SetBeta(m.id, !m.beta),
                          m.beta ? `${m.name} is off the beta.` : `${m.name} is on the beta.`,
                        )}
                    >
                      {m.beta ? "Take off the beta" : "Put on the beta"}
                    </button>
                    {#if !otherAdmin(m)}
                      <button
                        type="button"
                        class="button"
                        disabled={busy !== null || m.sessions === 0}
                        onclick={() => signOut(m)}
                      >
                        {m.name === me ? "Sign me out everywhere" : "Sign out everywhere"}
                      </button>
                    {/if}
                    {#if m.suspended}
                      <button
                        type="button"
                        class="button primary"
                        disabled={busy !== null}
                        onclick={() => act(m, () => Accounts.Restore(m.id), `${m.name} can sign in again.`)}
                      >
                        Restore
                      </button>
                    {:else if !m.admin}
                      <button
                        type="button"
                        class="button danger"
                        disabled={busy !== null}
                        onclick={() => (confirming = m.id)}
                      >
                        Suspend…
                      </button>
                    {/if}
                  </div>
                {/if}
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
    gap: 12px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .person {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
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

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 6px;
  }

  .row .button {
    flex: 1 1 140px;
  }

  .confirm {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-top: 6px;
    padding-top: 10px;
    border-top: 1px solid var(--surface-strong);
  }

  @media (min-width: 700px) {
    .people {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    }
  }
</style>
