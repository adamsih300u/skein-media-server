<script lang="ts">
  import type { ConvertBulk, ConvertGroup, ConvertJob } from "../../api/client";
  import { bulkConvertQueue, getConvertQueue } from "../../api/endpoints";
  import ConvertJobRow from "./ConvertJobRow.svelte";

  type View = "waiting" | "failed" | "done";
  type Props = {
    view: View;
    group: ConvertGroup;
    tick: number;
    now: number;
    act: (run: () => Promise<void>) => Promise<void>;
  };
  let { view, group, tick, now, act }: Props = $props();

  const step = 50;
  let open = $state(false);
  let shown = $state(step);
  let jobs = $state<ConvertJob[]>([]);
  let total = $state(0);
  let error = $state<string | null>(null);

  const scope = (): { group?: string; error?: string } => (view === "failed" ? { error: group.key } : { group: group.key });

  async function load(): Promise<void> {
    try {
      const q = await getConvertQueue({ view, ...scope(), limit: shown });
      jobs = q.jobs;
      total = q.total;
      error = null;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }
  $effect(() => {
    void tick;
    void shown;
    if (open) void load();
  });

  const bulk = (action: ConvertBulk["action"]): Promise<void> =>
    act(async () => {
      await bulkConvertQueue({ action, view, ...scope() });
    });
</script>

<li class="group">
  <div class="head">
    <button class="link" aria-expanded={open} onclick={() => (open = !open)}>
      {open ? "▾" : "▸"} {group.label}
    </button>
    <small>{group.count} {view}</small>
    {#if view === "waiting"}<button class="link" onclick={() => void bulk("top")}>Move to top</button>{/if}
    {#if view === "failed"}<button class="link" onclick={() => void bulk("retry")}>Retry all</button>{/if}
    <button class="link" onclick={() => void bulk("remove")}>Remove all</button>
  </div>
  {#if open}
    <ul>
      {#each jobs as job (job.id)}<ConvertJobRow {job} {now} {act} />{/each}
    </ul>
    {#if jobs.length < total}
      <button class="link" onclick={() => (shown += step)}>Show more ({total - jobs.length} left)</button>
    {/if}
    {#if error}<p class="error">{error}</p>{/if}
  {/if}
</li>

<style>
  .head {
    display: flex;
    align-items: baseline;
    gap: 0.75rem;
  }
  .head button:first-child {
    flex: 1;
    text-align: left;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small {
    color: var(--muted);
    font-size: 0.85rem;
  }
  ul {
    list-style: none;
    margin: 0.4rem 0 0.4rem 1rem;
    padding: 0;
    display: grid;
    gap: 0.4rem;
  }
  .error {
    color: var(--error);
  }
</style>
