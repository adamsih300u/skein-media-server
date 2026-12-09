<script lang="ts">
  import type { WorkerList } from "../api/client";
  import { forgetWorker, listWorkers } from "../api/endpoints";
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

  async function forget(id: string): Promise<void> {
    try {
      await forgetWorker(id);
      await refresh();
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
  {#if !list.enabled}
    <p class="muted">Workers are off. Set <code>SKEIN_CLUSTER_SECRET</code> on this server and restart it.</p>
  {/if}
  <ul>
    {#if list.local}
      <li>
        <strong>This server</strong>
        <span class="badge live">Live</span>
        <span class="muted">{list.local.encoder} · {list.local.active} converting</span>
      </li>
    {/if}
    {#each list.workers as w (w.id)}
      <li>
        <strong>{w.id}</strong>
        <span class="badge" class:live={w.live}>{w.live ? "Live" : "Not answering"}</span>
        <span class="muted">{w.encoder} · {w.active} converting · {w.url} · seen {ago(w.seenAt)}</span>
        {#if !w.live}
          <button type="button" onclick={() => void forget(w.id)}>Remove</button>
        {/if}
      </li>
    {/each}
  </ul>
  {#if list.enabled && list.workers.length === 0}
    <p class="muted">No worker has reported. Start one with <code>SKEIN_API_URL</code> set to this server.</p>
  {/if}
{/if}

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
  .badge {
    font-size: 0.75rem;
    padding: 0.05rem 0.5rem;
    border-radius: 1rem;
    border: 1px solid var(--error);
    color: var(--error);
  }
  .badge.live {
    color: #4caf7d;
    border-color: #4caf7d;
  }
  .error {
    color: var(--error);
  }
</style>
