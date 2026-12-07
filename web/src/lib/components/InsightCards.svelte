<script lang="ts">
  import type { WrappedInsight } from "../api/client";

  interface Props {
    insights: WrappedInsight[];
  }
  const { insights }: Props = $props();
</script>

{#if insights.length > 0}
  <section>
    <h2>What it says about you</h2>
    <ul>
      {#each insights as i (i.id)}
        <li><small>{i.title}</small><strong>{i.headline}</strong><span>{i.detail}</span></li>
      {/each}
    </ul>
  </section>
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(13rem, 1fr));
    gap: 0.8rem;
  }
  li {
    display: grid;
    align-content: start;
    padding: 0.8rem 1rem;
    border: 1px solid var(--line);
    border-radius: 0.6rem;
  }
  strong {
    font-size: 1.4rem;
  }
  small,
  span {
    color: var(--muted);
    font-size: 0.85rem;
  }
</style>
