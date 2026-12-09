<script lang="ts">
  import { changePassword } from "../api/endpoints";
  import LinkDevice from "./LinkDevice.svelte";
  import SubsonicPanel from "./SubsonicPanel.svelte";

  let current = $state("");
  let next = $state("");
  let again = $state("");
  let error = $state<string | null>(null);
  let done = $state(false);
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    error = null;
    done = false;
    if (next !== again) {
      error = "The new passwords don't match.";
      return;
    }
    busy = true;
    try {
      await changePassword(current, next);
      done = true;
      current = next = again = "";
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<div>
  <h2>Change password</h2>
  <form onsubmit={submit}>
    <label>Current password <input type="password" bind:value={current} required autocomplete="current-password" /></label>
    <label>New password <input type="password" bind:value={next} minlength="8" required autocomplete="new-password" /></label>
    <label>New password again <input type="password" bind:value={again} minlength="8" required autocomplete="new-password" /></label>
    {#if error}<p class="error">{error}</p>{/if}
    {#if done}<p class="muted">Password changed. Your other devices were signed out.</p>{/if}
    <button class="primary" disabled={busy}>Change password</button>
  </form>
  <h2>Sign in a TV</h2>
  <LinkDevice />
  <SubsonicPanel />
</div>

<style>
  div {
    max-width: 34rem;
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
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
