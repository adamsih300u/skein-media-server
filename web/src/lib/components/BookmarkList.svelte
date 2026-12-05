<script lang="ts">
  import type { ItemDetail } from "../api/client";
  import { bookmarks } from "../books/bookmarks.svelte";
  import { books } from "../books/engine.svelte";
  import { clock } from "../format";

  // A book's bookmarks on its page; a click plays from that place.
  interface Props {
    item: ItemDetail;
  }
  const { item }: Props = $props();

  const mine = $derived(bookmarks.bookId === item.id ? bookmarks.list : []);

  $effect(() => {
    void bookmarks.load(item.id).catch(() => {}); // the list stays empty
  });
</script>

{#if mine.length > 0}
  <h2>Bookmarks</h2>
  <ul>
    {#each mine as b (b.id)}
      <li>
        <button class="go" onclick={() => void books.open(item, false, b.positionMs)}>
          <span>{b.title || "Bookmark"}</span><span class="at">{clock(b.positionMs)}</span>
        </button>
        <button class="del" onclick={() => void bookmarks.remove(b.id)} aria-label="Delete bookmark">✕</button>
      </li>
    {/each}
  </ul>
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
    max-width: 40rem;
  }
  li {
    display: flex;
  }
  button {
    background: none;
    border: 0;
    color: inherit;
    padding: 0.35rem 0.5rem;
  }
  button:hover {
    background: #ffffff10;
  }
  .go {
    flex: 1;
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    text-align: left;
  }
  .at,
  .del {
    color: var(--muted);
  }
</style>
