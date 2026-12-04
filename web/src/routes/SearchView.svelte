<script lang="ts">
  import { listItems } from "../lib/api/endpoints";
  import PosterGrid from "../lib/components/PosterGrid.svelte";

  interface Props {
    q: string;
  }
  const { q }: Props = $props();

  const load = $derived((offset: number, limit: number) =>
    listItems({ search: q, kinds: ["movie", "series", "episode"], sort: "name", offset, limit }),
  );
</script>

<main>
  <h1>Results for “{q}”</h1>
  <PosterGrid {load} empty="No matches." />
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  h1 {
    font-size: 1.25rem;
  }
</style>
