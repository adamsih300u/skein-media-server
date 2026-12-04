<script lang="ts">
  import type { Library, SortField } from "../lib/api/client";
  import { listItems, listLibraries } from "../lib/api/endpoints";
  import PosterGrid from "../lib/components/PosterGrid.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  let library = $state<Library | null>(null);
  let sort = $state<SortField>("name");
  let total = $state<number | null>(null);

  $effect(() => {
    void listLibraries().then((libs) => (library = libs.find((l) => l.id === id) ?? null));
  });

  const sorts: { value: SortField; label: string; desc: boolean }[] = [
    { value: "name", label: "Name", desc: false },
    { value: "dateAdded", label: "Recently added", desc: true },
    { value: "year", label: "Year", desc: true },
    { value: "random", label: "Shuffle", desc: false },
  ];

  // A new function identity tells the grid to reload.
  const load = $derived.by(() => {
    const field = sort;
    const desc = sorts.find((x) => x.value === field)?.desc ?? false;
    return async (offset: number, limit: number) => {
      const page = await listItems({ libraryId: id, sort: field, desc, offset, limit });
      total = page.total;
      return page;
    };
  });
</script>

<main>
  <header>
    <h1>{library?.name ?? ""}</h1>
    {#if total !== null}<span class="count">{total}</span>{/if}
    <label>
      Sort
      <select bind:value={sort}>
        {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
      </select>
    </label>
  </header>
  <PosterGrid {load} empty="This library is empty. If a scan is running, items will appear shortly." />
</main>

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
  .count {
    color: var(--muted);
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
