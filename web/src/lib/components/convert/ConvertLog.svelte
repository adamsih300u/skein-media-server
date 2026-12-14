<script lang="ts">
  import type { ConvertEvent } from "../../api/client";
  import { getConvertJobEvents } from "../../api/endpoints";

  let { id, live }: { id: string; live: boolean } = $props();

  let events = $state<ConvertEvent[]>([]);
  let error = $state<string | null>(null);

  async function load(): Promise<void> {
    try {
      events = await getConvertJobEvents(id);
      error = null;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }
  $effect(() => {
    void load();
    if (!live) return;
    const t = setInterval(() => void load(), 5000);
    return () => clearInterval(t);
  });

  const time = (iso: string): string => new Date(iso).toLocaleTimeString();
</script>

{#if error}
  <p class="error">{error}</p>
{:else}
  <ol>
    {#each events as e, i (i)}
      <li><time>{time(e.at)}</time> <span class="try">#{e.attempt}</span> {e.text}</li>
    {:else}
      <li class="muted">No lines yet.</li>
    {/each}
  </ol>
{/if}

<style>
  ol {
    list-style: none;
    margin: 0.25rem 0 0;
    padding: 0.4rem 0.6rem;
    max-height: 14rem;
    overflow-y: auto;
    font: 0.8rem/1.4 ui-monospace, monospace;
    background: var(--surface, rgba(255, 255, 255, 0.04));
    border-radius: 6px;
  }
  time,
  .try,
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
