<script lang="ts">
  import type { HistoryGroup, WatchEntry } from "../api/client";
  import { listUsers } from "../api/endpoints";
  import { getWatchHistory } from "../api/historyEndpoints";
  import { href } from "../router.svelte";
  import { dayLabel } from "../when";
  import HistoryRow from "./HistoryRow.svelte";

  // What one account has played, a day at a time.
  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  const groups: Record<HistoryGroup, string> = { movies: "Movies and TV", videos: "Videos", music: "Music", audiobooks: "Audiobooks" };
  let group = $state<HistoryGroup>("movies");
  let entries = $state<WatchEntry[]>([]);
  let next = $state<number | undefined>(undefined);
  let loading = $state(true);
  let error = $state<string | null>(null);
  let name = $state("");
  let asked = 0; // an older answer must not replace a newer one

  async function load(offset: number): Promise<void> {
    const mine = ++asked;
    loading = true;
    error = null;
    try {
      const page = await getWatchHistory(id, group, offset);
      if (mine !== asked) return;
      entries = offset === 0 ? page.entries : [...entries, ...page.entries];
      next = page.nextOffset;
    } catch (e) {
      if (mine === asked) error = e instanceof Error ? e.message : String(e);
    } finally {
      if (mine === asked) loading = false;
    }
  }

  $effect(() => {
    void listUsers().then((all) => (name = all.find((u) => u.id === id)?.name ?? ""));
  });
  function show(g: HistoryGroup): void {
    group = g;
    entries = [];
    next = undefined;
    void load(0);
  }
  $effect(() => {
    if (id) void load(0);
  });

  const days = $derived.by(() => {
    const out: { label: string; entries: WatchEntry[] }[] = [];
    for (const e of entries) {
      const label = dayLabel(e.at);
      const last = out.at(-1);
      if (last?.label === label) last.entries.push(e);
      else out.push({ label, entries: [e] });
    }
    return out;
  });
</script>

<p><a href={href("/admin/users")}>← Users</a></p>
<h2>Watch history{name ? `: ${name}` : ""}</h2>
<div class="groups" role="group" aria-label="Show">
  {#each Object.entries(groups) as [g, label] (g)}
    <button class:primary={g === group} aria-pressed={g === group} onclick={() => show(g as HistoryGroup)}>{label}</button>
  {/each}
</div>

{#each days as day (day.label)}
  <h3>{day.label}</h3>
  <ul>
    {#each day.entries as e, i (i)}<HistoryRow entry={e} />{/each}
  </ul>
{/each}

{#if error}<p class="error">{error}</p>{/if}
{#if loading}<p class="muted">Loading…</p>
{:else if entries.length === 0 && !error}<p class="muted">Nothing played yet.</p>
{:else if next !== undefined}<button onclick={() => load(next ?? 0)}>Show more</button>{/if}

<style>
  .groups {
    display: flex;
    gap: 0.5rem;
    flex-wrap: wrap;
  }
  h3 {
    margin: 1.25rem 0 0.25rem;
    font-size: 1rem;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
