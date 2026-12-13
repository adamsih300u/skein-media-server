<script lang="ts">
  import { tick, untrack } from "svelte";
  import type { Item, ItemPage } from "../api/client";
  import Poster from "./Poster.svelte";

  interface Props {
    /** Loads one page starting at offset. Changing it resets the grid. */
    load: (offset: number, limit: number) => Promise<ItemPage>;
    wide?: boolean;
    /** Shapes the loading placeholders; each poster shapes itself. */
    square?: boolean;
    withYear?: boolean;
    empty?: string;
  }
  const { load, wide = false, square = false, withYear = false, empty = "Nothing here yet." }: Props = $props();

  const PAGE = 120;
  let items = $state<Item[]>([]);
  let total = $state<number | null>(null);
  let loading = $state(false);
  let error = $state<string | null>(null);
  let sentinel = $state<HTMLElement>();
  let gridEl = $state<HTMLElement>();
  let generation = 0;

  async function more(): Promise<void> {
    if (loading || (total !== null && items.length >= total)) return;
    loading = true;
    const gen = generation;
    try {
      const page = await load(items.length, PAGE);
      if (gen !== generation) return; // a newer load() replaced this grid
      items = [...items, ...page.items];
      total = page.total;
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      if (gen === generation) loading = false;
    }
  }

  /** Loads through the item at offset, then scrolls it to the top of the window. */
  export async function jumpTo(offset: number): Promise<void> {
    const gen = generation;
    while (items.length <= offset && (total === null || items.length < total)) {
      if (loading) {
        await new Promise((r) => setTimeout(r, 50));
        if (gen !== generation) return;
        continue;
      }
      loading = true;
      try {
        const page = await load(items.length, Math.min(500, offset + PAGE - items.length));
        if (gen !== generation) return;
        items = [...items, ...page.items];
        total = page.total;
        if (page.items.length === 0) break;
      } catch (e) {
        error = e instanceof Error ? e.message : String(e);
        return;
      } finally {
        if (gen === generation) loading = false;
      }
    }
    await tick();
    gridEl?.children[offset]?.scrollIntoView({ block: "start" });
  }

  // Reset whenever the loader changes (new library, new search).
  $effect(() => {
    void load;
    untrack(() => {
      generation++;
      items = [];
      total = null;
      error = null;
      loading = false;
      void more();
    });
  });

  // Fetch the next page well before the user reaches the end.
  $effect(() => {
    if (!sentinel) return;
    const io = new IntersectionObserver((es) => es.some((e) => e.isIntersecting) && void more(), {
      rootMargin: "1200px 0px",
    });
    io.observe(sentinel);
    return () => io.disconnect();
  });
</script>

{#if error}
  <p class="error">{error}</p>
{:else if total === 0}
  <p class="muted">{empty}</p>
{/if}

<div class="grid" class:wide bind:this={gridEl}>
  {#each items as item (item.id)}
    <Poster {item} {wide} {withYear} />
  {/each}
  {#if loading && items.length === 0}
    {#each { length: 12 }, i (i)}
      <div class="ghost" class:wide class:square></div>
    {/each}
  {/if}
</div>
<div bind:this={sentinel} aria-hidden="true"></div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(9.5rem, 1fr));
    gap: 1.25rem 1rem;
  }
  .grid > :global(*) {
    scroll-margin-top: 5rem; /* clears the sticky header after a letter jump */
  }
  .grid.wide {
    grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
  }
  .ghost {
    aspect-ratio: 2 / 3;
    border-radius: 0.4rem;
    background: var(--panel);
    animation: pulse 1.2s ease-in-out infinite alternate;
  }
  .ghost.square {
    aspect-ratio: 1;
  }
  .ghost.wide {
    aspect-ratio: 16 / 9;
  }
  @keyframes pulse {
    to {
      opacity: 0.5;
    }
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
