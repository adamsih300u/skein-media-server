<script lang="ts">
  import type { Item, ItemDetail } from "../api/client";
  import { listItems } from "../api/endpoints";
  import { clock } from "../format";
  import PosterGrid from "./PosterGrid.svelte";

  // What an author or book page adds under the hero: an author's books, or a
  // book's files in order. Playing a book arrives with the book player.
  interface Props {
    item: ItemDetail;
  }
  const { item }: Props = $props();

  let parts = $state<Item[]>([]);

  $effect(() => {
    parts = [];
    if (item.kind !== "book") return;
    void listItems({ parentId: item.id, kinds: ["part"], sort: "index", limit: 500 }).then((p) => (parts = p.items));
  });

  const loadBooks = $derived((offset: number, limit: number) =>
    listItems({ parentId: item.id, kinds: ["book"], sort: "name", offset, limit }),
  );
</script>

{#if item.kind === "author"}
  <h2>Books</h2>
  <PosterGrid load={loadBooks} empty="No books are visible to you." />
{:else if item.kind === "book"}
  <h2>Files</h2>
  <ol>
    {#each parts as p (p.id)}
      <li><span>{p.name}</span><span class="len">{p.durationMs ? clock(p.durationMs) : ""}</span></li>
    {/each}
  </ol>
{/if}

<style>
  ol {
    padding-left: 1.5rem;
    max-width: 40rem;
  }
  li {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.2rem 0;
  }
  .len {
    color: var(--muted);
  }
</style>
