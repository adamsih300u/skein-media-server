<script lang="ts">
  import type { Extra } from "../api/client";
  import { listItemExtras } from "../api/endpoints";
  import { groupExtras } from "../extras";
  import { duration, resolution } from "../format";

  interface Props {
    movieId: string;
    onplay: (extra: Extra) => void;
  }
  const { movieId, onplay }: Props = $props();

  let extras = $state<Extra[]>([]);

  $effect(() => {
    extras = [];
    // Extras are a nicety; a failure just leaves the section out.
    listItemExtras(movieId).then(
      (list) => (extras = list),
      () => (extras = []),
    );
  });
  const groups = $derived(groupExtras(extras));
</script>

{#each groups as group (group.kind)}
  <section>
    <h2>{group.heading}</h2>
    <ul>
      {#each group.items as x (x.id)}
        <li>
          <button class="name" type="button" onclick={() => onplay(x)}>&#9654; {x.name}</button>
          <span class="facts">{[duration(x.durationMs), resolution(x.width, x.height)].filter(Boolean).join("  ·  ")}</span>
        </li>
      {/each}
    </ul>
  </section>
{/each}

<style>
  h2 {
    font-size: 1.1rem;
    margin: 1.5rem 0 0.5rem;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    max-width: 36rem;
  }
  li {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--line);
  }
  .name {
    text-align: left;
    background: none;
    border: 0;
    padding: 0;
    color: inherit;
    cursor: pointer;
  }
  .name:hover,
  .name:focus-visible {
    color: var(--accent);
  }
  .facts {
    color: var(--muted);
    font-size: 0.85rem;
    white-space: nowrap;
  }
</style>
