<script lang="ts">
  import type { TrickplayJobs } from "../api/client";
  import { getTrickplayJobs } from "../api/endpoints";
  import { bytes } from "../format";

  let jobs = $state<TrickplayJobs | null>(null);
  let error = $state<string | null>(null);

  async function refresh(): Promise<void> {
    try {
      jobs = await getTrickplayJobs();
      error = null;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }
  $effect(() => {
    void refresh();
    const t = setInterval(() => void refresh(), 5000);
    return () => clearInterval(t);
  });
</script>

<h3>Scrub previews</h3>
{#if error}
  <p class="error">{error}</p>
{:else if jobs}
  <p class="muted">
    {jobs.queued} waiting · {jobs.running} running · {jobs.done} done · {jobs.failed} failed · {bytes(jobs.storedBytes) || "0 B"} stored
  </p>
  {#if jobs.lowSpace}
    <p class="error">The disk has under 20 GB left, so no title is cut. Free space or move the derived directory.</p>
  {/if}
  <ul>
    {#each jobs.jobs as j (j.itemId)}
      <li>
        <span>{j.name}</span>
        <span class="muted">{j.node ? `Cutting on ${j.node}` : "Starting"}</span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  ul {
    margin: 0.4rem 0 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: 0.3rem;
  }
  li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.2rem 0.8rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
    font-size: 0.85rem;
  }
</style>
