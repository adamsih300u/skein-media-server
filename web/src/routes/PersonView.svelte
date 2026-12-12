<script lang="ts">
  import type { PersonDetail } from "../lib/api/client";
  import { getPerson, listItems } from "../lib/api/endpoints";
  import PersonHeader from "../lib/components/PersonHeader.svelte";
  import PosterGrid from "../lib/components/PosterGrid.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  let person = $state<PersonDetail | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    getPerson(id).then(
      (p) => (person = p),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  // Newest first. Episodes are left out: a show's tile stands for its episodes.
  const load = $derived((offset: number, limit: number) =>
    listItems({ personId: id, kinds: ["movie", "series"], sort: "year", desc: true, offset, limit }),
  );
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if person}
    <PersonHeader {person} />
    <PosterGrid withYear {load} empty="No titles you can see." />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
  }
  .error {
    color: var(--error);
  }
</style>
