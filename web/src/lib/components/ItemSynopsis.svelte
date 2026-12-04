<script lang="ts">
  import type { ItemMetadata } from "../api/client";

  // What an item is about: tagline, plot, genres and studio. Renders nothing
  // when the library has no description for it yet.
  interface Props {
    meta: ItemMetadata | undefined;
  }
  const { meta }: Props = $props();
</script>

{#if meta && (meta.overview || meta.tagline || meta.genres.length || meta.studio)}
  <section>
    {#if meta.tagline}<p class="tagline">{meta.tagline}</p>{/if}
    {#if meta.overview}<p class="overview">{meta.overview}</p>{/if}
    {#if meta.genres.length || meta.studio}
      <ul>
        {#each meta.genres as g (g)}<li>{g}</li>{/each}
        {#if meta.studio}<li class="studio">{meta.studio}</li>{/if}
      </ul>
    {/if}
  </section>
{/if}

<style>
  section {
    max-width: 46rem;
    margin-bottom: 2rem;
  }
  p {
    margin: 0 0 0.9rem;
  }
  .tagline {
    color: var(--muted);
    font-style: italic;
  }
  .overview {
    line-height: 1.6;
  }
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    padding: 0.15rem 0.65rem;
    border: 1px solid var(--line);
    border-radius: 1rem;
    font-size: 0.8rem;
    color: var(--muted);
  }
  .studio {
    border-style: dashed;
  }
</style>
