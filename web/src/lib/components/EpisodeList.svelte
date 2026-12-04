<script lang="ts">
  import type { Item } from "../api/client";
  import { listItems } from "../api/endpoints";
  import { duration, episodeCode } from "../format";
  import { href } from "../router.svelte";

  interface Props {
    seasonId: string;
  }
  const { seasonId }: Props = $props();

  let episodes = $state<Item[] | null>(null);

  $effect(() => {
    episodes = null;
    void listItems({ parentId: seasonId, sort: "index", limit: 500 }).then((p) => (episodes = p.items));
  });
</script>

{#if episodes}
  <ol>
    {#each episodes as ep (ep.id)}
      <li>
        <a href={href(`/item/${ep.id}`)}>
          <span class="code">{episodeCode(ep) || "·"}</span>
          <span class="name">{ep.name}</span>
          <span class="dur">{duration(ep.durationMs)}</span>
        </a>
      </li>
    {/each}
  </ol>
{/if}

<style>
  ol {
    list-style: none;
    padding: 0;
    margin: 0;
    border-top: 1px solid var(--line);
  }
  a {
    display: grid;
    grid-template-columns: 5.5rem 1fr auto;
    gap: 1rem;
    padding: 0.75rem 0.5rem;
    border-bottom: 1px solid var(--line);
    color: inherit;
    text-decoration: none;
  }
  a:hover,
  a:focus-visible {
    background: var(--panel);
    outline: none;
  }
  .code,
  .dur {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
</style>
