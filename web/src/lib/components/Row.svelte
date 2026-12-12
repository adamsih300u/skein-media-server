<script lang="ts">
  import { fly } from "svelte/transition";
  import type { Item } from "../api/client";
  import Poster from "./Poster.svelte";

  interface Props {
    title: string;
    items: Item[];
    more?: string;
    /** A line under a poster, by item id. */
    captions?: ReadonlyMap<string, string>;
    /** Adds a dismiss entry to each poster's menu, labelled with `dismissLabel`. */
    ondismiss?: (id: string) => void;
    dismissLabel?: string;
    /** The caption already names the episode code, so line 2 shows the episode title alone. */
    codeInCaption?: boolean;
    /** The server's 16:9 picture tag by item id. Given, the row draws wide cards. */
    cards?: ReadonlyMap<string, string>;
    /** Where a poster goes instead of its title page, by item id. */
    links?: ReadonlyMap<string, string>;
  }
  const { title, items, more, captions, ondismiss, dismissLabel = "Dismiss", codeInCaption = false, cards, links }: Props = $props();

  const CELL = $derived(cards ? 256 : 152); // a 16rem card or a 9.5rem poster column, px
  const GAP = 16;

  let width = $state(0);
  let page = $state(0);
  let dir = $state(1);
  let touchX = 0;

  const perPage = $derived(Math.max(1, Math.floor((width + GAP) / (CELL + GAP))));
  const pages = $derived(Math.max(1, Math.ceil(items.length / perPage)));
  const current = $derived(Math.min(page, pages - 1));
  const visible = $derived(items.slice(current * perPage, (current + 1) * perPage));

  function go(delta: number) {
    const next = Math.min(pages - 1, Math.max(0, current + delta));
    if (next === current) return;
    dir = delta;
    page = next;
  }
  function onTouchEnd(e: TouchEvent) {
    const dx = (e.changedTouches[0]?.clientX ?? touchX) - touchX;
    if (Math.abs(dx) > 50) go(dx < 0 ? 1 : -1);
  }
</script>

{#if items.length > 0}
  <section>
    <header>
      <h2>{title}</h2>
      {#if more}<a href={more}>See all</a>{/if}
      {#if pages > 1}
        <nav aria-label="{title} pages">
          <button type="button" onclick={() => go(-1)} disabled={current === 0} aria-label="Previous page">‹</button>
          <span>{current + 1} / {pages}</span>
          <button type="button" onclick={() => go(1)} disabled={current === pages - 1} aria-label="Next page">›</button>
        </nav>
      {/if}
    </header>
    <div
      class="viewport"
      bind:clientWidth={width}
      ontouchstart={(e) => (touchX = e.touches[0]?.clientX ?? 0)}
      ontouchend={onTouchEnd}
      role="presentation"
    >
      {#key current}
        <div class="page" style:--cell="{CELL}px" in:fly={{ x: dir * 40, duration: 180 }}>
          {#each visible as item (item.id)}
            <div class="cell">
              <Poster {item} {codeInCaption} to={links?.get(item.id)} card={cards ? (cards.get(item.id) ?? "") : undefined} action={ondismiss ? { label: dismissLabel, run: () => ondismiss(item.id) } : undefined} />
              {#if captions?.get(item.id)}<p class="caption" title={captions.get(item.id)}>{captions.get(item.id)}</p>{/if}
            </div>
          {/each}
        </div>
      {/key}
    </div>
  </section>
{/if}

<style>
  section {
    margin-bottom: 2rem;
  }
  header {
    display: flex;
    align-items: baseline;
    gap: 1rem;
  }
  h2 {
    font-size: 1.1rem;
    margin: 0 0 0.75rem;
  }
  a {
    color: var(--muted);
    font-size: 0.85rem;
  }
  nav {
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--muted);
    font-size: 0.85rem;
  }
  nav button {
    font-size: 1.1rem;
    line-height: 1;
    padding: 0.15rem 0.6rem;
  }
  .viewport {
    overflow: hidden;
    padding: 0.25rem 0.25rem 0.75rem;
  }
  .caption {
    margin: 0.35rem 0 0;
    font-size: 0.8rem;
    color: var(--muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .page {
    display: grid;
    grid-template-columns: repeat(auto-fill, var(--cell));
    gap: 1rem;
  }
</style>
