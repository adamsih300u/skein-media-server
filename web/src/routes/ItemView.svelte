<script lang="ts">
  import type { ItemDetail } from "../lib/api/client";
  import { getItem, listItems } from "../lib/api/endpoints";
  import EpisodeList from "../lib/components/EpisodeList.svelte";
  import PosterGrid from "../lib/components/PosterGrid.svelte";
  import StreamTable from "../lib/components/StreamTable.svelte";
  import { bytes, duration, episodeCode, resolution } from "../lib/format";
  import { href } from "../lib/router.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  let item = $state<ItemDetail | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    item = null;
    error = null;
    getItem(id).then(
      (it) => (item = it),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  const loadSeasons = $derived((offset: number, limit: number) =>
    listItems({ parentId: id, sort: "index", offset, limit }),
  );
  const facts = $derived(
    item
      ? [
          item.kind === "episode" ? episodeCode(item) : item.year ? String(item.year) : "",
          duration(item.durationMs),
          resolution(item.width, item.height),
          item.container?.toUpperCase() ?? "",
          bytes(item.sizeBytes),
        ].filter(Boolean)
      : [],
  );
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if item}
    {#if item.seriesId}
      <a class="crumb" href={href(`/item/${item.seriesId}`)}>Back to series</a>
    {/if}
    <h1>{item.name}</h1>
    {#if facts.length}<p class="facts">{facts.join("  ·  ")}</p>{/if}

    {#if item.kind === "series"}
      <h2>Seasons</h2>
      <PosterGrid load={loadSeasons} />
    {:else if item.kind === "season"}
      <EpisodeList seasonId={item.id} />
    {:else}
      <p class="note">Playback arrives in the next milestone.</p>
      <StreamTable streams={item.streams} />
      {#if item.path}<p class="path"><code>{item.path}</code></p>{/if}
    {/if}
  {:else}
    <div class="ghost"></div>
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
    max-width: 72rem;
  }
  .crumb {
    color: var(--muted);
    font-size: 0.85rem;
  }
  h1 {
    margin: 0.5rem 0;
  }
  h2 {
    font-size: 1.1rem;
  }
  .facts {
    color: var(--muted);
    margin: 0 0 1.5rem;
  }
  .note {
    color: var(--muted);
    font-style: italic;
  }
  .path {
    color: var(--muted);
    font-size: 0.8rem;
    word-break: break-all;
  }
  .ghost {
    height: 3rem;
    width: 40%;
    border-radius: 0.4rem;
    background: var(--panel);
  }
  .error {
    color: var(--error);
  }
</style>
