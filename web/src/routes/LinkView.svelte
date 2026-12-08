<script lang="ts">
  import { approveCode, getCodeRequest } from "../lib/api/signInEndpoints";
  import type { CodeRequest } from "../lib/api/client";
  import "../lib/components/settings-form.css";
  import { session } from "../lib/session.svelte";

  let { code: initial }: { code: string } = $props();

  // svelte-ignore state_referenced_locally
  let code = $state(initial);
  let request = $state<CodeRequest | null>(null);
  let done = $state(false);
  let error = $state<string | null>(null);
  let busy = $state(false);

  const digits = $derived(code.replace(/\D/g, ""));

  async function run(work: () => Promise<void>): Promise<void> {
    busy = true;
    error = null;
    try {
      await work();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
      request = null;
    } finally {
      busy = false;
    }
  }

  // Looking up first, even for a code that came in the address, means nobody
  // approves a device without seeing which one it is.
  function find(e: SubmitEvent): void {
    e.preventDefault();
    done = false;
    void run(async () => {
      request = await getCodeRequest(digits);
    });
  }

  function approve(): void {
    void run(async () => {
      await approveCode(digits);
      done = true;
      request = null;
      code = "";
    });
  }
</script>

<main>
  <h1>Sign in a TV</h1>
  {#if request}
    <p>This device wants to sign in as <strong>{session.user?.name}</strong>:</p>
    <dl>
      <dt>Device</dt>
      <dd>{request.deviceName || "Unnamed device"}</dd>
      <dt>App</dt>
      <dd>{request.client || "Unknown app"}</dd>
      <dt>Address</dt>
      <dd>{request.address}</dd>
    </dl>
    <p class="muted">Approve only a code you can see on your own screen.</p>
    <div class="row">
      <button class="primary" disabled={busy} onclick={approve}>Sign it in</button>
      <button disabled={busy} onclick={() => (request = null)}>Cancel</button>
    </div>
  {:else}
    <form class="settings" onsubmit={find}>
      <label>
        Code shown on the device
        <input bind:value={code} inputmode="numeric" autocomplete="one-time-code" placeholder="123456" required />
      </label>
      <button class="primary" disabled={busy || digits.length !== 6}>Continue</button>
    </form>
    {#if done}<p class="muted">Done. The device will sign in within a few seconds.</p>{/if}
  {/if}
  {#if error}<p class="error">{error}</p>{/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
    max-width: 34rem;
  }
  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 0.35rem 1rem;
  }
  dt {
    color: var(--muted);
  }
  dd {
    margin: 0;
  }
  .row {
    display: flex;
    gap: 0.75rem;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
