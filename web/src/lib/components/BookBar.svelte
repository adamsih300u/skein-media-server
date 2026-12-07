<script lang="ts">
  import { bookmarks } from "../books/bookmarks.svelte";
  import { books } from "../books/engine.svelte";
  import { imageUrl } from "../images";
  import { href } from "../router.svelte";
  import PlayerButton from "./PlayerButton.svelte";
  import SpokenBar from "./SpokenBar.svelte";

  const book = $derived(books.book);
  const chapter = $derived(books.chapters[books.chapter]?.title);

  let marked = $state(false);
  async function mark(): Promise<void> {
    if (!book) return;
    await bookmarks.add(book.id, books.position, chapter ?? "");
    marked = true;
    setTimeout(() => (marked = false), 1500);
  }
</script>

{#if book}
  <SpokenBar
    player={books}
    label="Book player"
    title={book.name}
    href={href(`/item/${book.id}`)}
    line={chapter ?? ""}
    art={imageUrl(book, "primary", 96)}
    chapters={books.chapters}
    onstep={(d) => books.chapterStep(d)}
  >
    {#snippet extra()}
      <PlayerButton class={{ on: marked }} label="Add bookmark" title={marked ? "Bookmarked" : "Add bookmark"} icon="bookmark" size={20} onclick={() => void mark().catch(() => {})} />
    {/snippet}
  </SpokenBar>
{/if}
