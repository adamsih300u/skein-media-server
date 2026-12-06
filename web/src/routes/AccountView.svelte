<script lang="ts">
  import { changePassword, getBudget, getPreferences, setPreferences } from "../lib/api/endpoints";
  import { allowanceText } from "../lib/budget";
  import AbsImportPanel from "../lib/components/AbsImportPanel.svelte";
  import SubsonicPanel from "../lib/components/SubsonicPanel.svelte";
  import { session } from "../lib/session.svelte";

  let current = $state("");
  let next = $state("");
  let again = $state("");
  let error = $state<string | null>(null);
  let done = $state(false);
  let busy = $state(false);

  let allowance = $state<string | null>(null);
  $effect(() => {
    getBudget().then(
      (b) => (allowance = allowanceText(b)),
      () => {},
    );
  });

  let accept = $state<boolean | null>(null);
  let prefError = $state<string | null>(null);
  $effect(() => {
    getPreferences()
      .then((p) => (accept = p.acceptRecommendations))
      .catch((e: unknown) => (prefError = e instanceof Error ? e.message : String(e)));
  });

  async function toggleAccept(): Promise<void> {
    if (accept === null) return;
    prefError = null;
    try {
      accept = (await setPreferences({ acceptRecommendations: accept })).acceptRecommendations;
    } catch (e) {
      accept = !accept;
      prefError = e instanceof Error ? e.message : String(e);
    }
  }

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

<main>
  <h1>{session.user?.name}</h1>
  {#if allowance}
    <h2>Viewing time</h2>
    <p class="muted">{allowance}</p>
  {/if}
  <h2>Recommendations</h2>
  <label class="check">
    <input type="checkbox" disabled={accept === null} bind:checked={() => accept ?? false, (v) => (accept = v)} onchange={toggleAccept} />
    Let others recommend things to me
  </label>
  {#if prefError}<p class="error">{prefError}</p>{/if}
  <SubsonicPanel />
  <AbsImportPanel />
  <h2>Change password</h2>
  <form onsubmit={submit}>
    <label>Current password <input type="password" bind:value={current} required autocomplete="current-password" /></label>
    <label>New password <input type="password" bind:value={next} minlength="8" required autocomplete="new-password" /></label>
    <label>New password again <input type="password" bind:value={again} minlength="8" required autocomplete="new-password" /></label>
    {#if error}<p class="error">{error}</p>{/if}
    {#if done}<p class="muted">Password changed. Your other devices were signed out.</p>{/if}
    <button class="primary" disabled={busy}>Change password</button>
  </form>
</main>

<style>
  main {
    padding: 1.5rem 2rem;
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
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 1rem;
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
