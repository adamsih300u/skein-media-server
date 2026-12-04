<script lang="ts">
  import type { Person } from "../api/client";

  // Credited cast as a wrapping list of name and role.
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
        <strong>{p.name}</strong>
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
  strong {
    font-size: 0.9rem;
    font-weight: 600;
  }
  span {
    color: var(--muted);
    font-size: 0.8rem;
  }
</style>
