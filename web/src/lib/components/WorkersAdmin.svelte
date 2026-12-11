<script lang="ts">
  import type { WorkerList } from "../api/client";
  import { listWorkers } from "../api/endpoints";
  import ApiKeysPanel from "./ApiKeysPanel.svelte";
  import MarkerQueue from "./MarkerQueue.svelte";
  import TrickplayQueue from "./TrickplayQueue.svelte";
  import WorkerCard from "./WorkerCard.svelte";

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
  {#if list.local}
    <p>
      <strong>This server</strong>
      <span class="muted">{list.local.encoder} · {list.local.active} converting</span>
    </p>
  {/if}
  <div class="cards">
    {#each list.workers as w (w.id)}
      <WorkerCard worker={w} changed={() => void refresh()} />
    {/each}
  </div>
  {#if list.workers.length === 0}
    <p class="muted">No worker has connected.</p>
  {/if}
{/if}

<MarkerQueue />
<TrickplayQueue />

<h3>Worker keys</h3>
<p class="muted">Set <code>SKEIN_API_URL</code> to this server's address and <code>SKEIN_API_KEY</code> to a key below. Set <code>SKEIN_TARGET=scanner</code> to make a worker scan libraries too. Revoke a key to disconnect its workers.</p>
<ApiKeysPanel scope="worker" suggest="Worker" />

<style>
  .cards {
    display: grid;
    gap: 0.9rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
