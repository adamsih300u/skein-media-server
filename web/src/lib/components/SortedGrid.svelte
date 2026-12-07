<script lang="ts">
  import { listItems } from "../api/endpoints";
  import { loadSort, saveSort, sortChoices } from "../sorting";
  import PosterGrid from "./PosterGrid.svelte";

  // A library's albums or books, with a choice of order.
  interface Props {
    libraryId: string;
    kind: "album" | "book";
    empty: string;
  }
  const { libraryId, kind, empty }: Props = $props();

  const choices = $derived(sortChoices(kind));
  let sort = $derived(loadSort(kind));

  const load = $derived((offset: number, limit: number) =>
    listItems({ libraryId, kinds: [kind], sort: sort.field, desc: sort.desc, offset, limit }),
  );

  function pick(field: string): void {
    const next = choices.find((c) => c.field === field);
    if (!next) return;
    saveSort(kind, next.field);
    sort = next;
  }
</script>

<label>
  Sort by
  <select value={sort.field} onchange={(e) => pick(e.currentTarget.value)}>
    {#each choices as c (c.field)}<option value={c.field}>{c.label}</option>{/each}
  </select>
</label>
<PosterGrid square withYear={sort.field === "year"} {load} {empty} />

<style>
  label {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 1rem;
    color: var(--muted);
    font-size: 0.85rem;
  }
</style>
