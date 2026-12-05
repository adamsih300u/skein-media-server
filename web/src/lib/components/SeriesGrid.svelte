<script lang="ts">
  import type { SeriesSummary } from "../api/client";
  import { listBookSeries } from "../api/endpoints";
  import { href } from "../router.svelte";

  // The series of an audiobook library as cover tiles.
  interface Props {
    libraryId: string;
  }
  const { libraryId }: Props = $props();

  let list = $state<SeriesSummary[] | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    list = null;
    listBookSeries(libraryId).then(
      (l) => (list = l),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  const cover = (s: SeriesSummary): string => `/api/v1/items/${s.coverBookId}/images/primary?maxWidth=360`;
</script>

{#if error}
  <p class="error">{error}</p>
{:else if list && list.length === 0}
  <p class="muted">No series yet.</p>
{/if}
<div class="grid">
  {#each list ?? [] as s (s.id)}
    <a class="tile" href={href(`/series/${s.id}`)} title={s.name}>
      <div class="art"><img src={cover(s)} alt="" loading="lazy" decoding="async" /></div>
      <div class="name">{s.name}</div>
      <div class="sub">{s.bookCount} {s.bookCount === 1 ? "book" : "books"}</div>
    </a>
  {/each}
</div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(9.5rem, 1fr));
    gap: 1.25rem 1rem;
  }
  .tile {
    display: block;
    color: inherit;
    text-decoration: none;
  }
  .art {
    aspect-ratio: 2 / 3;
    border-radius: 0.4rem;
    overflow: hidden;
    background: var(--panel);
    box-shadow: 0 1px 3px #0006;
  }
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .name {
    margin-top: 0.4rem;
    font-weight: 600;
  }
  .sub {
    font-size: 0.85rem;
    opacity: 0.7;
  }
</style>
