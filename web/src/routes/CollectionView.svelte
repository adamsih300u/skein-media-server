<script lang="ts">
  import type { Collection } from "../lib/api/client";
  import { listCollections } from "../lib/api/collectionEndpoints";
  import TitleList from "../lib/components/TitleList.svelte";
  import type { TitleFilter } from "../lib/titleFilter";

  interface Props {
    id: string;
    filter: TitleFilter;
  }
  const { id, filter }: Props = $props();

  let collection = $state<Collection | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    listCollections().then(
      (list) => {
        collection = list.find((c) => c.id === id) ?? null;
        if (!collection) error = "This collection is gone, or you can't see its titles. Go back to Home.";
      },
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });
</script>

{#if collection}
  <TitleList name={collection.name} scope={{ collectionId: id }} path={`/collection/${id}`} {filter} empty="This collection has no titles." />
{:else if error}
  <main><p>{error}</p></main>
{/if}

<style>
  main {
    padding: 1.5rem 2rem;
  }
  p {
    color: var(--error);
  }
</style>
