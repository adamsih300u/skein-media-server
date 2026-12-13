<script lang="ts">
  import { untrack } from "svelte";
  import type { LetterEntry, Library, SortField } from "../lib/api/client";
  import { itemLetters, listItems, listLibraries } from "../lib/api/endpoints";
  import LetterRail from "../lib/components/LetterRail.svelte";
  import AudiobookLibrary from "../lib/components/AudiobookLibrary.svelte";
  import MusicLibrary from "../lib/components/MusicLibrary.svelte";
  import PosterGrid from "../lib/components/PosterGrid.svelte";
  import VideoLibrary from "../lib/components/VideoLibrary.svelte";

  interface Props {
    id: string;
    /** The open folder of a videos library; empty is the top. */
    folder: string;
  }
  const { id, folder }: Props = $props();

  let library = $state<Library | null>(null);
  let sort = $state<SortField>("name");
  let total = $state<number | null>(null);
  let version = $state(0); // bump to reload the grid
  const reload = (): void => untrack(() => void version++);

  async function refreshLibrary(): Promise<void> {
    library = (await listLibraries()).find((l) => l.id === id) ?? null;
  }
  $effect(() => {
    void refreshLibrary();
  });

  // While a scan runs, items arrive in batches. Reload a short grid on its
  // own; on a long one, offer the new items so scrolling never jumps.
  const scanning = $derived(library?.scan?.state === "queued" || library?.scan?.state === "running");
  const fresh = $derived(library && total !== null ? Math.max(library.itemCount - total, 0) : 0);
  $effect(() => {
    if (!scanning) return;
    const t = setInterval(() => void refreshLibrary(), 3000);
    return () => {
      clearInterval(t);
      reload(); // scan ended or page left: pick up the final batch
    };
  });
  $effect(() => {
    if (fresh > 0 && (total ?? 0) < 120) reload();
  });

  // Movies and TV shows in Name order get an A to Z rail (GET /items/letters).
  let grid = $state<ReturnType<typeof PosterGrid>>();
  let letters = $state<LetterEntry[]>([]);
  const railed = $derived(sort === "name" && (library?.kind === "movies" || library?.kind === "shows"));
  $effect(() => {
    void version;
    if (!railed) {
      letters = [];
      return;
    }
    let live = true;
    itemLetters({ libraryId: id })
      .then((l) => live && (letters = l))
      .catch(() => live && (letters = []));
    return () => {
      live = false;
    };
  });

  const sorts: { value: SortField; label: string; desc: boolean }[] = [
    { value: "name", label: "Name", desc: false },
    { value: "dateAdded", label: "Recently added", desc: true },
    { value: "year", label: "Year", desc: true },
    { value: "random", label: "Shuffle", desc: false },
  ];

  // A new function identity tells the grid to reload.
  const load = $derived.by(() => {
    void version;
    const field = sort;
    const desc = sorts.find((x) => x.value === field)?.desc ?? false;
    return async (offset: number, limit: number) => {
      const page = await listItems({ libraryId: id, sort: field, desc, offset, limit });
      total = page.total;
      return page;
    };
  });
</script>

{#if !library}
  <!-- the type decides the page -->
{:else if library.kind === "music"}
  <MusicLibrary {library} />
{:else if library.kind === "audiobooks"}
  <AudiobookLibrary {library} />
{:else if library.kind === "videos"}
  <VideoLibrary {library} {folder} />
{:else}
<main>
  <header>
    <h1>{library.name}</h1>
    {#if total !== null}<span class="count">{total}</span>{/if}
    {#if fresh > 0}<button class="fresh" onclick={reload}>{fresh} new, show</button>{/if}
    <label>
      Sort
      <select bind:value={sort}>
        {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
      </select>
    </label>
  </header>
  <div class="body">
    <div class="fill">
      <PosterGrid bind:this={grid} {load} empty="This library is empty. If a scan is running, items will appear shortly." />
    </div>
    {#if letters.length > 1}<LetterRail {letters} onjump={(o) => void grid?.jumpTo(o)} />{/if}
  </div>
</main>
{/if}

<style>
  main {
    padding: 1.5rem 2rem;
  }
  header {
    display: flex;
    align-items: baseline;
    gap: 1rem;
    margin-bottom: 1.25rem;
  }
  h1 {
    margin: 0;
    font-size: 1.5rem;
  }
  .body {
    display: flex;
    gap: 0.75rem;
  }
  .fill {
    flex: 1;
    min-width: 0;
  }
  .count {
    color: var(--muted);
  }
  .fresh {
    font-size: 0.8rem;
  }
  label {
    margin-left: auto;
    color: var(--muted);
    font-size: 0.85rem;
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
</style>
