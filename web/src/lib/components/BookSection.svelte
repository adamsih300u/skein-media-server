<script lang="ts">
  import type { Chapter, ItemDetail } from "../api/client";
  import { listChapters, listItems } from "../api/endpoints";
  import { books } from "../books/engine.svelte";
  import { clock } from "../format";
  import BookInfo from "./BookInfo.svelte";
  import BookmarkList from "./BookmarkList.svelte";
  import PosterGrid from "./PosterGrid.svelte";

  // What an author or book page adds under the hero: an author's books, or a
  // book's chapters, where a click starts playing at that chapter.
  interface Props {
    item: ItemDetail;
  }
  const { item }: Props = $props();

  let chapters = $state<Chapter[]>([]);
  const current = $derived(books.book?.id === item.id ? books.chapter : -1);

  $effect(() => {
    chapters = [];
    if (item.kind !== "book") return;
    void listChapters(item.id).then((c) => (chapters = c));
  });

  const loadBooks = $derived((offset: number, limit: number) =>
    listItems({ parentId: item.id, kinds: ["book"], sort: "name", offset, limit }),
  );
</script>

{#if item.kind === "author"}
  <h2>Books</h2>
  <PosterGrid square load={loadBooks} empty="No books are visible to you." />
{:else if item.kind === "book"}
  {#if item.book}<BookInfo info={item.book} />{/if}
  {#if chapters.length > 0}<h2>Chapters</h2>
  <ol>
    {#each chapters as c, i (i)}
      <li class:now={i === current}>
        <button onclick={() => void books.open(item, false, c.startMs)}>
          <span>{c.title || `Chapter ${i + 1}`}</span><span class="len">{clock(c.startMs)}</span>
        </button>
      </li>
    {/each}
  </ol>
  {/if}
  <BookmarkList {item} />
{/if}

<style>
  ol {
    list-style: none;
    padding: 0;
    max-width: 40rem;
  }
  button {
    width: 100%;
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.35rem 0.5rem;
    background: none;
    border: 0;
    color: inherit;
    text-align: left;
  }
  button:hover {
    background: #ffffff10;
  }
  .now button {
    color: var(--accent);
  }
  .len {
    color: var(--muted);
  }
</style>
