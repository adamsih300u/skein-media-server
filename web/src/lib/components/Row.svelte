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
    /** Shows a dismiss button on each poster. */
    ondismiss?: (id: string) => void;
  }
  const { title, items, more, captions, ondismiss }: Props = $props();

  const CELL = 152; // 9.5rem poster column, px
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
        <div class="page" in:fly={{ x: dir * 40, duration: 180 }}>
          {#each visible as item (item.id)}
            <div class="cell">
              <Poster {item} />
              {#if captions?.get(item.id)}<p class="caption" title={captions.get(item.id)}>{captions.get(item.id)}</p>{/if}
              {#if ondismiss}
                <button type="button" class="dismiss" aria-label="Dismiss" title="Dismiss" onclick={() => ondismiss(item.id)}>×</button>
              {/if}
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
  .cell {
    position: relative;
  }
  .caption {
    margin: 0.35rem 0 0;
    font-size: 0.8rem;
    color: var(--muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dismiss {
    position: absolute;
    top: 0.3rem;
    right: 0.3rem;
    width: 1.6rem;
    height: 1.6rem;
    padding: 0;
    border-radius: 50%;
    line-height: 1;
    opacity: 0;
  }
  .cell:hover .dismiss,
  .dismiss:focus-visible {
    opacity: 1;
  }
  @media (hover: none) {
    .dismiss {
      opacity: 1;
    }
  }
  .page {
    display: grid;
    grid-template-columns: repeat(auto-fill, 9.5rem);
    gap: 1rem;
  }
</style>
