<script lang="ts">
  import type { ConvertQueue } from "../../api/client";
  import { bulkConvertQueue, clearConvertQueue, getConvertQueue, setConvertPaused } from "../../api/endpoints";
  import { bytes } from "../../format";
  import ConvertGroupBlock from "./ConvertGroupBlock.svelte";
  import ConvertJobRow from "./ConvertJobRow.svelte";

  type View = ConvertQueue["view"];
  const step = 50;
  const tabs: { view: View; label: string; states: string[] }[] = [
    { view: "active", label: "Active", states: ["running"] },
    { view: "waiting", label: "Waiting", states: ["queued"] },
    { view: "failed", label: "Failed", states: ["failed"] },
    { view: "done", label: "Done", states: ["done", "matched"] },
  ];

  let view = $state<View>("active");
  let shown = $state(step);
  let queue = $state<ConvertQueue | null>(null);
  let error = $state<string | null>(null);
  let now = $state(Date.now());
  let tick = $state(0);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  async function refresh(): Promise<void> {
    try {
      const q = await getConvertQueue({ view, limit: shown });
      if (q.view !== view) return;
      queue = q;
      now = Date.now();
      tick = now;
      error = null;
    } catch (err) {
      error = message(err);
    }
  }
  $effect(() => {
    void view;
    void shown;
    void refresh();
    const t = setInterval(() => void refresh(), 5000);
    return () => clearInterval(t);
  });

  function pick(next: View): void {
    view = next;
    shown = step;
  }

  async function act(run: () => Promise<void>): Promise<void> {
    try {
      await run();
      await refresh();
    } catch (err) {
      error = message(err);
    }
  }

  const count = (states: string[]): number => states.reduce((n, s) => n + (queue?.counts[s] ?? 0), 0);
  const grouped = (v: View): v is "waiting" | "failed" | "done" => v !== "active";
  const empty: Record<View, string> = {
    active: "Nothing is converting.",
    waiting: "Nothing is waiting.",
    failed: "Nothing failed.",
    done: "Nothing finished yet.",
  };
  const more = (): number => (queue ? queue.total - queue.groups.length - queue.jobs.length : 0);
</script>

<h3>Conversion queue</h3>
{#if queue}
  <p class="muted">{bytes(queue.savedBytes) || "0 B"} freed</p>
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
  <div class="tabs" role="tablist">
    {#each tabs as t (t.view)}
      <button
        role="tab"
        aria-selected={view === t.view}
        class:on={view === t.view}
        class:bad={t.view === "failed" && count(t.states) > 0}
        onclick={() => pick(t.view)}>{t.label} ({count(t.states)})</button>
    {/each}
  </div>
  <ul>
    {#each queue.jobs as job (job.id)}
      <ConvertJobRow {job} {now} {act} />
    {/each}
    {#if grouped(queue.view)}
      {#each queue.groups as group (group.key)}
        <ConvertGroupBlock view={queue.view} {group} {tick} {now} {act} />
      {/each}
    {/if}
    {#if queue.jobs.length + queue.groups.length === 0}
      <li class="muted">{empty[view]}</li>
    {/if}
  </ul>
  {#if more() > 0}
    <button class="link" onclick={() => (shown += step)}>Show more ({more()} left)</button>
  {/if}
  {#if view === "done" && queue.total > 0}
    <button class="link" onclick={() => void act(clearConvertQueue)}>Clear finished</button>
  {/if}
  {#if view === "failed" && queue.total > 0}
    <button class="link" onclick={() => void act(async () => void (await bulkConvertQueue({ action: "retry", view: "failed" })))}>Retry all failed</button>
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
  .tabs {
    display: flex;
    gap: 0.25rem;
    margin: 0.5rem 0;
    flex-wrap: wrap;
  }
  .tabs button {
    padding: 0.25rem 0.75rem;
    border: 1px solid var(--border, transparent);
    border-radius: 999px;
    background: none;
    color: inherit;
    cursor: pointer;
  }
  .tabs .on {
    font-weight: 600;
    background: var(--surface, rgba(128, 128, 128, 0.2));
  }
  .tabs .bad {
    color: var(--error);
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
