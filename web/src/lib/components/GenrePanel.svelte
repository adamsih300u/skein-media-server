<script lang="ts">
  import type { ItemFilters } from "../api/client";
  import { collectionEntries, genreEntries, sameFilter, type FilterEntry, type TitleFilter } from "../titleFilter";

  // Genres and collections beside a list. Picking one narrows the list (ADR 0093).
  interface Props {
    filters: ItemFilters;
    chosen: TitleFilter;
    onpick: (f: TitleFilter) => void;
    onclose: () => void;
  }
  const { filters, chosen, onpick, onclose }: Props = $props();

  let panel = $state<HTMLElement>();
  $effect(() => {
    const at = panel?.querySelector<HTMLElement>("[aria-current=true]");
    at?.focus({ preventScroll: true });
    at?.scrollIntoView({ block: "nearest" });
  });
</script>

{#snippet entry(label: string, filter: TitleFilter, count?: number)}
  <button type="button" aria-current={sameFilter(filter, chosen)} onclick={() => onpick(filter)}>
    <span>{label}</span>
    {#if count !== undefined}<span class="count">{count}</span>{/if}
  </button>
{/snippet}

{#snippet group(title: string, entries: FilterEntry[])}
  {#if entries.length > 0}
    <h2>{title}</h2>
    {#each entries as e (e.label)}{@render entry(e.label, e.filter, e.count)}{/each}
  {/if}
{/snippet}

<svelte:window onkeydown={(e) => e.key === "Escape" && onclose()} />

<nav class="panel" aria-label="Genre" bind:this={panel}>
  {@render entry("All", {})}
  {@render group("Genres", genreEntries(filters))}
  {@render group("Collections", collectionEntries(filters))}
</nav>

<style>
  .panel {
    position: sticky;
    top: 5rem;
    align-self: flex-start;
    flex: 0 0 14rem;
    max-height: calc(100vh - 6rem);
    overflow-y: auto;
    padding: 0.4rem;
    background: var(--panel);
    border: 1px solid var(--line);
    border-radius: 0.5rem;
  }
  h2 {
    margin: 0.75rem 0.6rem 0.25rem;
    color: var(--muted);
    font-size: 0.75rem;
  }
  button {
    display: flex;
    justify-content: space-between;
    gap: 0.75rem;
    width: 100%;
    padding: 0.4rem 0.6rem;
    border: 0;
    border-radius: 0.3rem;
    background: none;
    text-align: left;
  }
  button:hover,
  button:focus-visible {
    background: var(--line);
    outline: none;
  }
  button[aria-current="true"] {
    color: var(--accent);
    font-weight: 600;
  }
  .count {
    color: var(--muted);
    font-weight: 400;
  }
  /* A phone has no room beside the grid, so the panel covers its right side. */
  @media (max-width: 40rem) {
    .panel {
      position: fixed;
      inset: 4.5rem 0.75rem auto auto;
      z-index: 40;
      width: 14rem;
      box-shadow: 0 10px 30px #000a;
    }
  }
</style>
