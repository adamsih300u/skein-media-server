<script lang="ts">
  import type { Person } from "../api/client";
  import { href } from "../router.svelte";

  // Credited cast as a wrapping list of name and role. A name opens that
  // person's titles.
  interface Props {
    cast: Person[];
  }
  const { cast }: Props = $props();
</script>

{#if cast.length}
  <h2>Cast</h2>
  <ul>
    {#each cast as p, i (i)}
      <li>
        {#if p.id}
          <a class="name" href={href(`/person/${p.id}`)}>{p.name}</a>
        {:else}
          <strong>{p.name}</strong>
        {/if}
        {#if p.role}<span>{p.role}</span>{/if}
      </li>
    {/each}
  </ul>
{/if}

<style>
  h2 {
    font-size: 1.1rem;
  }
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(11rem, 1fr));
    gap: 0.75rem 1.25rem;
    margin: 0 0 1.5rem;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    min-width: 0;
  }
  strong,
  .name {
    font-size: 0.9rem;
    font-weight: 600;
  }
  .name {
    color: inherit;
    text-decoration: none;
  }
  .name:hover,
  .name:focus-visible {
    color: var(--accent);
    text-decoration: underline;
  }
  span {
    color: var(--muted);
    font-size: 0.8rem;
  }
</style>
