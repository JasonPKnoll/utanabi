<script lang="ts">
  import { toast, toastError } from "../lib/toasts.svelte";
  import {
    Service as Accounts,
    type Member,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/accounts";
  import { account } from "../lib/account.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { adminHref } from "../lib/route";

  // One account, and what an admin can do about it: the actions sit here, a tap past the list of people, so none is
  // taken by a stray tap on the list. Put them on the beta or take them off, sign them out everywhere (after a lost
  // phone, say), or suspend them, so they can't sign in until they're restored; their songs and progress are kept.
  // Other admins are left to the admin command on the server's machine.
  let { id }: { id: number } = $props();

  let member = $state<Member | null>(null);
  let missing = $state(false);
  let failure = $state<AppError | null>(null);
  let busy = $state(false);
  let confirming = $state(false);

  const me = $derived(account.me?.user ?? "");

  function load() {
    Accounts.Members()
      .then((list) => {
        member = (list ?? []).find((m) => m.id === id) ?? null;
        missing = member === null;
      })
      .catch((err: unknown) => (failure = toAppError(err)));
  }
  load();

  async function act(f: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await f();
      toast.success(done);
      load();
    } catch (err) {
      toastError(err);
    } finally {
      busy = false;
      confirming = false;
    }
  }

  async function signOut(m: Member) {
    busy = true;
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
      busy = false;
    }
  }

  function day(ms: number): string {
    return new Date(ms).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
  }

  function count(n: number, one: string, many: string): string {
    return `${n} ${n === 1 ? one : many}`;
  }
</script>

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={adminHref} aria-label="Back to Admin">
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
    <div class="topbar-title"><h1>{member?.name ?? "Account"}</h1></div>
  </header>

  <main>
    {#if failure?.code === "forbidden"}
      <p class="alert" role="alert">Only an admin can see this page.</p>
    {:else if failure}
      <p class="alert" role="alert">{failure.message}</p>
    {:else if missing}
      <p class="muted">There's no such account on this server.</p>
      <a class="button" href={adminHref}>Back to Admin</a>
    {:else if member === null}
      <p class="muted">Loading…</p>
    {:else}
      {@const m = member}
      {@const otherAdmin = m.admin && m.name !== me}
      <section class="card" aria-label="About {m.name}">
        <div class="who">
          <span class="name" class:off={m.suspended}>{m.name}</span>
          {#if m.name === me}<span class="chip">You</span>{/if}
          {#if m.admin}<span class="chip accent">Admin</span>{/if}
          {#if m.beta}<span class="chip accent">Beta</span>{/if}
          {#if m.suspended}<span class="chip danger">Suspended</span>{/if}
        </div>
        <dl>
          <dt>Joined</dt>
          <dd>{day(m.createdAt)}</dd>
          <dt>Last signed in</dt>
          <dd>{m.lastSignIn > 0 ? day(m.lastSignIn) : "Not since joining"}</dd>
          <dt>Songs</dt>
          <dd>{m.songs}</dd>
          <dt>Passkeys</dt>
          <dd>{m.passkeys}</dd>
          <dt>Open sessions</dt>
          <dd>{m.sessions}</dd>
        </dl>
      </section>

      <section aria-labelledby="beta">
        <h2 id="beta">Beta</h2>
        <p class="muted small">
          {m.beta ? `${m.name} sees features still being made.` : `${m.name} sees only what's ready for everyone.`}
        </p>
        <button
          type="button"
          class="button"
          aria-pressed={m.beta}
          disabled={busy}
          onclick={() =>
            act(
              () => Accounts.SetBeta(m.id, !m.beta),
              m.beta ? `${m.name} is off the beta.` : `${m.name} is on the beta.`,
            )}
        >
          {m.beta ? "Take off the beta" : "Put on the beta"}
        </button>
      </section>

      {#if !otherAdmin}
        <section aria-labelledby="sessions">
          <h2 id="sessions">Sessions</h2>
          <p class="muted small">
            Ends {m.name === me
              ? "every one of your sessions, this one too"
              : `their ${count(m.sessions, "open session", "open sessions")}`}, on every device. {m.name === me
              ? "You"
              : "They"} can sign in again with a passkey.
          </p>
          <button type="button" class="button" disabled={busy || m.sessions === 0} onclick={() => signOut(m)}>
            {m.name === me ? "Sign me out everywhere" : "Sign out everywhere"}
          </button>
        </section>
      {/if}

      {#if m.suspended}
        <section aria-labelledby="access">
          <h2 id="access">Access</h2>
          <p class="muted small">{m.name} can't sign in. Restoring gives them back their account as it was.</p>
          <button
            type="button"
            class="button primary"
            disabled={busy}
            onclick={() => act(() => Accounts.Restore(m.id), `${m.name} can sign in again.`)}
          >
            Restore {m.name}
          </button>
        </section>
      {:else if !m.admin}
        <section aria-labelledby="access">
          <h2 id="access">Access</h2>
          {#if confirming}
            <div class="confirm" role="group" aria-label="Suspend {m.name}?">
              <p class="small">
                Suspend {m.name}? They're signed out now and can't sign in until restored. Their songs and progress are
                kept.
              </p>
              <div class="row">
                <button
                  type="button"
                  class="button danger"
                  disabled={busy}
                  onclick={() => act(() => Accounts.Suspend(m.id), `${m.name} is suspended.`)}
                >
                  Suspend {m.name}
                </button>
                <button type="button" class="button" onclick={() => (confirming = false)}>Cancel</button>
              </div>
            </div>
          {:else}
            <p class="muted small">Suspending signs {m.name} out and keeps them out until restored.</p>
            <button type="button" class="button danger" disabled={busy} onclick={() => (confirming = true)}>
              Suspend…
            </button>
          {/if}
        </section>
      {:else}
        <p class="muted small">
          {m.name === me ? "You're" : `${m.name} is`} an admin. Admins are made, unmade, and never suspended from the app:
          that's the admin command on the server's machine.
        </p>
      {/if}
    {/if}
  </main>
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 24px;
    padding: 12px 0 max(32px, env(safe-area-inset-bottom));
  }

  p {
    margin: 0;
  }

  section {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  h2 {
    margin: 0;
    font-size: 0.8125rem;
    font-weight: 650;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .small {
    font-size: 0.875rem;
  }

  .card {
    padding: 16px;
    border-radius: 16px;
    background: var(--surface);
  }

  .who {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }

  .name {
    font-size: 1.125rem;
    font-weight: 650;
    overflow-wrap: anywhere;
  }

  .name.off {
    color: var(--muted);
    text-decoration: line-through;
  }

  .chip.danger {
    color: var(--danger);
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 6px 16px;
    margin: 6px 0 0;
    font-size: 0.9375rem;
  }

  dt {
    color: var(--muted);
  }

  dd {
    margin: 0;
  }

  .confirm {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .row .button {
    flex: 1 1 140px;
  }

  @media (min-width: 700px) {
    main {
      max-width: 560px;
    }
  }
</style>
