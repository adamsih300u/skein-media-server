<script lang="ts">
  import type { Library } from "../api/client";
  import { listItems } from "../api/endpoints";
  import PosterGrid from "./PosterGrid.svelte";
  import SeriesGrid from "./SeriesGrid.svelte";

  interface Props {
    library: Library;
  }
  const { library }: Props = $props();

  const tabs = ["books", "authors", "series"] as const;
  type Tab = (typeof tabs)[number];
  let tab = $state<Tab>("books");

  const loadAuthors = $derived((offset: number, limit: number) =>
    listItems({ libraryId: library.id, kinds: ["author"], sort: "name", offset, limit }),
  );
  const loadBooks = $derived((offset: number, limit: number) =>
    listItems({ libraryId: library.id, kinds: ["book"], sort: "name", offset, limit }),
  );
</script>

<main>
  <h1>{library.name}</h1>
  <nav aria-label="Audiobook sections">
    {#each tabs as t (t)}
      <button class:on={tab === t} aria-current={tab === t} onclick={() => (tab = t)}>{t[0]?.toUpperCase()}{t.slice(1)}</button>
    {/each}
  </nav>
  {#if tab === "authors"}
    <PosterGrid square load={loadAuthors} empty="No authors yet. If a scan is running, they will appear shortly." />
  {:else if tab === "series"}
    <SeriesGrid libraryId={library.id} />
  {:else}
    <PosterGrid square load={loadBooks} empty="No books yet." />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
  }
  h1 {
    margin: 0 0 1rem;
    font-size: 1.5rem;
  }
  nav {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1.25rem;
  }
  nav button.on {
    background: var(--accent);
    color: var(--accent-text);
  }
</style>
