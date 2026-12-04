<script lang="ts">
  import type { Item } from "../api/client";
  import Poster from "./Poster.svelte";

  interface Props {
    title: string;
    items: Item[];
    more?: string;
  }
  const { title, items, more }: Props = $props();
</script>

{#if items.length > 0}
  <section>
    <header>
      <h2>{title}</h2>
      {#if more}<a href={more}>See all</a>{/if}
    </header>
    <div class="row">
      {#each items as item (item.id)}
        <div class="cell"><Poster {item} /></div>
      {/each}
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
  .row {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 9.5rem;
    gap: 1rem;
    overflow-x: auto;
    padding: 0.25rem 0.25rem 0.75rem;
    scroll-snap-type: x proximity;
  }
  .cell {
    scroll-snap-align: start;
  }
</style>
