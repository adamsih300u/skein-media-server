<script lang="ts">
  import type { SeriesSummary } from "../lib/api/client";
  import { getBookSeries, listItems } from "../lib/api/endpoints";
  import PosterGrid from "../lib/components/PosterGrid.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  let series = $state<SeriesSummary | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    getBookSeries(id).then(
      (s) => (series = s),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  // Books in the series' own order: by number, unnumbered ones last.
  const load = $derived((offset: number, limit: number) =>
    listItems({ bookSeriesId: id, kinds: ["book"], sort: "sequence", offset, limit }),
  );
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if series}
    <h1>{series.name}</h1>
    <p class="muted">{series.bookCount} {series.bookCount === 1 ? "book" : "books"}</p>
    <PosterGrid square {load} empty="No books in this series." />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
  }
  h1 {
    margin: 0;
    font-size: 1.5rem;
  }
</style>
