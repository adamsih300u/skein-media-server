<script lang="ts">
  import type { Collection, Library } from "../api/client";
  import { listCollections } from "../api/collectionEndpoints";
  import { href } from "../router.svelte";
  import LibraryCover from "./LibraryCover.svelte";
  import TileLink from "./TileLink.svelte";

  // The Collections library: one tile per collection (ADR 0094).
  interface Props {
    library: Library;
  }
  const { library }: Props = $props();

  let list = $state<Collection[]>([]);
  let error = $state<string | null>(null);
  $effect(() => {
    listCollections().then(
      (c) => (list = c),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });
</script>

<main>
  <h1>{library.name}</h1>
  {#if error}<p class="error">{error}</p>{/if}
  <nav aria-label={library.name}>
    {#each list as c (c.id)}
      <TileLink href={href(`/collection/${c.id}`)}>
        {#snippet cover()}<LibraryCover lib={c} />{/snippet}
        <strong>{c.name}</strong>
        <span>{c.itemCount} {c.itemCount === 1 ? "title" : "titles"}</span>
      </TileLink>
    {/each}
  </nav>
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  h1 {
    margin: 0 0 1.25rem;
    font-size: 1.5rem;
  }
  nav {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem;
  }
  .error {
    color: var(--error);
  }
</style>
