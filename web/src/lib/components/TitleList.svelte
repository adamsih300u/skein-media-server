<script lang="ts">
  import type { Snippet } from "svelte";
  import type { ItemFilters, LetterEntry, SortField } from "../api/client";
  import { listFilters, itemLetters, listItems } from "../api/endpoints";
  import { href, router } from "../router.svelte";
  import { collectionEntries, filterPath, type TitleFilter } from "../titleFilter";
  import GenrePanel from "./GenrePanel.svelte";
  import LetterRail from "./LetterRail.svelte";
  import PosterGrid from "./PosterGrid.svelte";

  // Movies and shows of one library or one collection: sort, Genre panel, A to Z rail and grid.
  interface Props {
    name: string;
    scope: { libraryId: string } | { collectionId: string };
    /** This page's address without a choice. */
    path: string;
    filter: TitleFilter;
    empty: string;
    /** Bump to reload. */
    version?: number;
    /** The number of titles listed, null until loaded. */
    total?: number | null;
    /** Extra header content, after the count. */
    note?: Snippet;
  }
  let { name, scope, path, filter, empty, version = 0, total = $bindable(null), note }: Props = $props();

  let sort = $state<SortField>("name");
  let filters = $state<ItemFilters | null>(null);
  let open = $state(false);

  const query = $derived({ ...scope, ...filter });
  const offered = $derived(filters !== null && filters.genres.length + filters.collections.length > 0);
  const picked = $derived.by(() => {
    if (filter.genre) return `Genre: ${filter.genre}`;
    const c = filters && collectionEntries(filters).find((e) => e.filter.collectionId === filter.collectionId);
    return c ? `Collection: ${c.label}` : "Genre";
  });

  $effect(() => {
    void version;
    let live = true;
    listFilters(scope)
      .then((f) => live && (filters = f))
      .catch(() => live && (filters = null));
    return () => {
      live = false;
    };
  });

  function pick(f: TitleFilter): void {
    open = false;
    router.go(href(filterPath(path, f)), true);
  }

  // Name order gets an A to Z rail (GET /items/letters).
  let grid = $state<ReturnType<typeof PosterGrid>>();
  let letters = $state<LetterEntry[]>([]);
  $effect(() => {
    void version;
    if (sort !== "name") {
      letters = [];
      return;
    }
    let live = true;
    itemLetters(query)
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
    const q = query;
    const desc = sorts.find((x) => x.value === field)?.desc ?? false;
    return async (offset: number, limit: number) => {
      const page = await listItems({ ...q, sort: field, desc, offset, limit });
      total = page.total;
      return page;
    };
  });
</script>

<main>
  <header>
    <h1>{name}</h1>
    {#if total !== null}<span class="count">{total}</span>{/if}
    {@render note?.()}
    <div class="tools">
      {#if offered}
        <button type="button" aria-expanded={open} onclick={() => (open = !open)}>{picked}</button>
      {/if}
      <label>
        Sort
        <select bind:value={sort}>
          {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
        </select>
      </label>
    </div>
  </header>
  <div class="body">
    <div class="fill">
      <PosterGrid bind:this={grid} {load} {empty} />
    </div>
    {#if open && filters}<GenrePanel {filters} chosen={filter} onpick={pick} onclose={() => (open = false)} />{/if}
    {#if letters.length > 1}<LetterRail {letters} onjump={(o) => void grid?.jumpTo(o)} />{/if}
  </div>
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  header {
    display: flex;
    flex-wrap: wrap;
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
  .tools {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-left: auto;
  }
  label {
    color: var(--muted);
    font-size: 0.85rem;
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
</style>
