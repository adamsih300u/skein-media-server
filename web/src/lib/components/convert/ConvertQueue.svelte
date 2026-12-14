<script lang="ts">
  import type { ConvertJob, ConvertQueue } from "../../api/client";
  import { clearConvertQueue, getConvertQueue, removeConvertJob, retryConvertJob, setConvertPaused } from "../../api/endpoints";
  import { bytes } from "../../format";

  let queue = $state<ConvertQueue | null>(null);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  async function refresh(): Promise<void> {
    try {
      queue = await getConvertQueue();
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

  async function act(run: () => Promise<void>): Promise<void> {
    try {
      await run();
      await refresh();
    } catch (err) {
      error = message(err);
    }
  }

  const stateLabels: Record<ConvertJob["state"], string> = {
    queued: "Waiting",
    running: "Converting",
    done: "Done",
    failed: "Failed",
    matched: "Already matches",
  };

  function title(j: ConvertJob): string {
    if (j.kind !== "episode" || !j.seriesName) return j.name;
    const code = `S${String(j.seasonNumber ?? 0).padStart(2, "0")}E${String(j.episodeNumber ?? 0).padStart(2, "0")}`;
    return `${j.seriesName} ${code} ${j.name}`;
  }

  function detail(j: ConvertJob): string {
    if (j.state === "running") return `${Math.round(j.progress * 100)}%${j.node ? ` on ${j.node}` : ""}`;
    if (j.state === "failed") return j.error ?? "Failed";
    if (j.state === "done" && j.sourceSize > 0)
      return `${bytes(j.sourceSize)} to ${bytes(j.resultSize)}`;
    return stateLabels[j.state];
  }
</script>

<h3>Conversion queue</h3>
{#if queue}
  <p class="muted">
    {queue.counts.queued ?? 0} waiting · {queue.counts.running ?? 0} converting · {queue.counts.done ?? 0} done ·
    {queue.counts.failed ?? 0} failed · {bytes(queue.savedBytes) || "0 B"} freed
  </p>
  <p class="muted">
    {#if queue.paused}
      Paused. Workers take no new job. Running jobs finish.
    {:else}
      Pausing lets running jobs finish and holds the rest.
    {/if}
    <button class="link" onclick={() => void act(() => setConvertPaused(!queue!.paused))}>
      {queue.paused ? "Resume" : "Pause"}
    </button>
  </p>
  <ul>
    {#each queue.jobs as j (j.id)}
      <li>
        <span><strong>{title(j)}</strong><small class:bad={j.state === "failed"}>{j.profileName} · {detail(j)}</small></span>
        {#if j.state === "failed"}<button class="link" onclick={() => void act(() => retryConvertJob(j.id))}>Retry</button>{/if}
        {#if j.state !== "running"}<button class="link" onclick={() => void act(() => removeConvertJob(j.id))}>Remove</button>{/if}
      </li>
    {:else}
      <li class="muted">Nothing queued.</li>
    {/each}
  </ul>
  {#if queue.jobs.some((j) => j.state === "done" || j.state === "failed" || j.state === "matched")}
    <button class="link" onclick={() => void act(clearConvertQueue)}>Clear finished</button>
  {/if}
{/if}
{#if error}<p class="error">{error}</p>{/if}

<style>
  ul {
    list-style: none;
    margin: 0 0 0.5rem;
    padding: 0;
    display: grid;
    gap: 0.4rem;
    max-width: 40rem;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  li span {
    flex: 1;
    min-width: 0;
    display: grid;
  }
  strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small,
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .bad,
  .error {
    color: var(--error);
  }
</style>
