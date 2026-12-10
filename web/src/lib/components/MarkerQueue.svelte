<script lang="ts">
  import type { MarkerJobs } from "../api/client";
  import { getMarkerJobs } from "../api/endpoints";

  let jobs = $state<MarkerJobs | null>(null);
  let error = $state<string | null>(null);
  const stepLabel: Record<string, string> = { fingerprint: "Hearing the intro", credits: "Looking for the credits" };

  async function refresh(): Promise<void> {
    try {
      jobs = await getMarkerJobs();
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
  // Waiting titles are only counted; running and failed ones are listed.
  const shown = $derived((jobs?.jobs ?? []).filter((j) => j.state !== "queued"));
</script>

<h3>Intro and credits</h3>
{#if error}
  <p class="error">{error}</p>
{:else if jobs}
  <p class="muted">{jobs.queued} waiting · {jobs.running} running · {jobs.done} done · {jobs.failed} failed</p>
  <ul>
    {#each shown as j (j.itemId)}
      <li>
        <span>{j.name}</span>
        {#if j.state === "running"}
          <span class="muted">{stepLabel[j.step] ?? "Starting"}{j.node ? ` on ${j.node}` : ""}</span>
        {:else}
          <span class="error">{j.error}</span>
        {/if}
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
