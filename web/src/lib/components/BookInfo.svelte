<script lang="ts">
  import type { BookInfo } from "../api/client";
  import { href } from "../router.svelte";

  // What metadata says about a book: series, narrator, genres and the blurb.
  interface Props {
    info: BookInfo;
  }
  const { info }: Props = $props();

  const facts = $derived(
    [
      info.narrator ? `Narrated by ${info.narrator}` : "",
      info.publisher ?? "",
      info.language ?? "",
    ].filter((f) => f !== ""),
  );
</script>

{#if info.series.length > 0}
  <p class="series">
    {#each info.series as s, i (s.id)}
      {i > 0 ? " · " : ""}<a href={href(`/series/${s.id}`)}>{s.name}</a>{s.sequence ? ` #${s.sequence}` : ""}
    {/each}
  </p>
{/if}
{#if facts.length > 0}<p class="facts">{facts.join(" · ")}</p>{/if}
{#if info.genres.length > 0}<p class="facts">{info.genres.join(", ")}</p>{/if}
{#if info.description}<p class="blurb">{info.description}</p>{/if}

<style>
  p {
    margin: 0.3rem 0;
    max-width: 40rem;
  }
  .series {
    color: var(--accent);
    font-weight: 600;
  }
  .facts {
    color: var(--muted);
  }
  .blurb {
    white-space: pre-line;
    line-height: 1.5;
  }
</style>
