<script lang="ts">
  import type { WorkerList } from "../api/client";
  import { listWorkers } from "../api/endpoints";
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
  import { ago } from "../when";

  let list = $state<WorkerList | null>(null);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  async function refresh(): Promise<void> {
    try {
      list = await listWorkers();
      error = null;
    } catch (err) {
      error = message(err);
    }
  }

  $effect(() => {
    void refresh();
    const t = setInterval(() => void refresh(), 5000);
    return () => clearInterval(t);
  });
</script>

<h2>Workers</h2>
{#if error}
  <p class="error">{error}</p>
{/if}
{#if list}
  <ul>
    {#if list.local}
      <li>
        <strong>This server</strong>
        <span class="muted">{list.local.encoder} · {list.local.active} converting</span>
      </li>
    {/if}
    {#each list.workers as w (w.id)}
      <li>
        <strong>{w.id}</strong>
        <span class="muted">{w.encoder} · {w.active} converting · connected {ago(w.connectedAt)}</span>
      </li>
    {/each}
  </ul>
  {#if list.workers.length === 0}
    <p class="muted">No worker is connected.</p>
  {/if}
{/if}

<h3>Worker keys</h3>
<p class="muted">Set <code>SKEIN_API_URL</code> to this server's address and <code>SKEIN_API_KEY</code> to a key below. Revoke a key to disconnect its workers.</p>
<ApiKeysPanel scope="worker" suggest="Worker" />

<style>
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: 0.6rem;
  }
  li {
    display: flex;
    gap: 0.6rem;
    align-items: baseline;
    flex-wrap: wrap;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
