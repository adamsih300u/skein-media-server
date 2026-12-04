<script lang="ts">
  import { completeSetup, getSetupState, login } from "../lib/api/endpoints";
  import SkeinMark from "../lib/components/SkeinMark.svelte";
  import { session } from "../lib/session.svelte";

  // One screen for both first run (create the admin) and sign in.
  const setupState = getSetupState();
  let username = $state("");
  let password = $state("");
  let code = $state("");
  let busy = $state(false);
  let error = $state<string | null>(null);

  async function submit(e: SubmitEvent, firstRun: boolean): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      const s = firstRun ? await completeSetup(code, username, password) : await login(username, password);
      session.signIn(s);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<main>
  <div class="mark"><SkeinMark size={140} /></div>
  {#await setupState}
    <p class="muted">Connecting...</p>
  {:then firstRun}
    <form onsubmit={(e) => submit(e, firstRun)}>
      {#if firstRun}
        <p>Welcome. Create the admin account to get started.</p>
        <label>
          Setup code
          <input bind:value={code} autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX-XXXX" required />
          <small>Shown in the server log, and saved as setup-code in Skein's data folder.</small>
        </label>
      {/if}
      <label>
        User name
        <input bind:value={username} autocomplete="username" required />
      </label>
      <label>
        Password
        <input
          bind:value={password}
          type="password"
          autocomplete={firstRun ? "new-password" : "current-password"}
          minlength={firstRun ? 8 : undefined}
          required
        />
      </label>
      {#if error}<p class="error">{error}</p>{/if}
      <button class="primary" disabled={busy}>{firstRun ? "Create admin" : "Sign in"}</button>
    </form>
  {:catch err}
    <p class="error">Can't reach the server: {err instanceof Error ? err.message : String(err)}</p>
  {/await}
</main>

<style>
  main {
    max-width: 22rem;
    margin: 12vh auto 0;
    padding: 0 1.5rem;
  }
  .mark {
    display: grid;
    justify-content: center;
    margin-bottom: 1.5rem;
  }
  form {
    display: grid;
    gap: 1rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .muted {
    color: var(--muted);
  }
  small {
    font-size: 0.8rem;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
