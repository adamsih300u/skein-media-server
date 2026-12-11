<script lang="ts">
  import type { WorkerList } from "../api/client";
  import { listWorkers } from "../api/endpoints";
  import { href } from "../router.svelte";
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
    <p class="muted">No worker has connected. Make a worker key in <a href={href("/admin/keys")}>Admin &gt; API keys</a>.</p>
  {/if}
{/if}

<MarkerQueue />
<TrickplayQueue />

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
