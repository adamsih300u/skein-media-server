<script lang="ts">
  import { bookmarks } from "../books/bookmarks.svelte";
  import { books } from "../books/engine.svelte";
  import { clock } from "../format";
  import { imageUrl } from "../images";
  import { href } from "../router.svelte";
  import Icon from "./Icon.svelte";

  // The bar along the bottom while a book is open. Like the music bar it
  // survives page changes, so a book keeps playing while you browse.
  const book = $derived(books.book);
  const art = $derived(book ? imageUrl(book, "primary", 96) : undefined);
  const chapter = $derived(books.chapters[books.chapter]?.title);
  const left = $derived(Math.max(books.duration - books.position, 0));
  const sleepLabel = $derived(books.sleep.minutes === 0 ? "Sleep" : `${Math.ceil(books.sleep.left / 60_000)} min`);

  let marked = $state(false);
  async function mark(): Promise<void> {
    if (!book) return;
    await bookmarks.add(book.id, books.position, chapter ?? "");
    marked = true;
    setTimeout(() => (marked = false), 1500);
  }

  let height = $state(0);
  $effect(() => {
    const root = document.documentElement.style;
    if (book) root.setProperty("--player-h", `${height}px`);
    else root.removeProperty("--player-h");
    return () => root.removeProperty("--player-h");
  });
</script>

{#if book}
  <div class="bar" role="region" aria-label="Book player" bind:clientHeight={height}>
    {#if art}<img src={art} alt="" />{:else}<div class="img"></div>{/if}
    <div class="meta">
      <a href={href(`/item/${book.id}`)}><strong>{book.name}</strong></a>
      <span>{books.error ?? (books.waiting ? "Loading…" : (chapter ?? ""))}</span>
    </div>
    <div class="transport">
      <button class="icon" onclick={() => books.chapterStep(-1)} aria-label="Previous chapter"><Icon name="previous" /></button>
      <button class="icon" onclick={books.back} aria-label="Back 15 seconds" title="Back 15 seconds"><Icon name="replay" size={24} /></button>
      <button class="icon play" onclick={() => books.toggle()} aria-label={books.paused ? "Play" : "Pause"}><Icon name={books.paused ? "play" : "pause"} size={26} /></button>
      <button class="icon" onclick={books.forward} aria-label="Forward 30 seconds" title="Forward 30 seconds"><Icon name="forward" size={24} /></button>
      <button class="icon" onclick={() => books.chapterStep(1)} aria-label="Next chapter"><Icon name="next" /></button>
    </div>
    <div class="seek">
      <span>{clock(books.position)}</span>
      <input type="range" min="0" max={books.duration || 1} step="1000" value={books.position} aria-label="Seek" onchange={(e) => books.seek(Number(e.currentTarget.value))} />
      <span>-{clock(left)}</span>
    </div>
    <div class="opts">
      <button class="icon txt" class:on={books.rate !== 1} onclick={() => books.cycleSpeed()} aria-label="Speed {books.rate}" title="Playback speed">{books.rate}×</button>
      <button class="icon" class:on={marked} onclick={() => void mark().catch(() => {})} aria-label="Add bookmark" title={marked ? "Bookmarked" : "Add bookmark"}><Icon name="bookmark" size={20} /></button>
      <button class="icon txt" class:on={books.sleep.minutes > 0} onclick={() => books.sleep.cycle()} aria-label="Sleep timer" title="Sleep timer">{sleepLabel}</button>
      <button class="icon" onclick={() => books.close()} aria-label="Close player">✕</button>
    </div>
  </div>
{/if}

<style>
  .bar {
    position: fixed;
    inset: auto 0 0 0;
    z-index: 30;
    display: grid;
    grid-template-columns: 3rem minmax(8rem, 1fr) auto minmax(8rem, 2fr) auto;
    align-items: center;
    gap: 1rem;
    padding: 0.5rem 1rem;
    background: color-mix(in srgb, var(--panel) 94%, transparent);
    backdrop-filter: blur(10px);
    border-top: 1px solid #ffffff14;
  }
  img,
  .img {
    width: 3rem;
    height: 3rem;
    border-radius: 0.3rem;
    object-fit: cover;
    background: var(--bg);
  }
  .meta {
    display: grid;
    min-width: 0;
  }
  .meta a {
    color: inherit;
    text-decoration: none;
  }
  .meta strong,
  .meta span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta span,
  .seek span {
    color: var(--muted);
    font-size: 0.8rem;
  }
  .transport,
  .opts,
  .seek {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .seek input {
    flex: 1;
  }
  .icon {
    background: none;
    padding: 0.25rem;
    display: inline-flex;
    color: inherit;
  }
  .icon.on {
    color: var(--accent, #7aa2ff);
  }
  .txt {
    font-size: 0.85rem;
    white-space: nowrap;
  }
  @media (max-width: 52rem) {
    .bar {
      grid-template-columns: 3rem 1fr auto;
    }
    .seek,
    .opts .txt,
    .transport .icon:not(.play) {
      display: none;
    }
  }
</style>
