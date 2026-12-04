<script lang="ts">
  import type { ItemDetail } from "../lib/api/client";
  import { getItem, listItems } from "../lib/api/endpoints";
  import EpisodeList from "../lib/components/EpisodeList.svelte";
  import ExtrasList from "../lib/components/ExtrasList.svelte";
  import Player from "../lib/components/Player.svelte";
  import PosterGrid from "../lib/components/PosterGrid.svelte";
  import StreamTable from "../lib/components/StreamTable.svelte";
  import UserDataButtons from "../lib/components/UserDataButtons.svelte";
  import { bytes, clock, duration, episodeCode, resolution } from "../lib/format";
  import { imageUrl } from "../lib/images";
  import { href } from "../lib/router.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  /** What is playing: the item itself, or one of its extras. */
  interface Playing {
    id: string;
    name: string;
    extra: boolean;
    fromStart: boolean;
  }

  let item = $state<ItemDetail | null>(null);
  let error = $state<string | null>(null);
  let playing = $state<Playing | null>(null);

  $effect(() => {
    item = null;
    error = null;
    getItem(id).then(
      (it) => (item = it),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  // After the player closes, pick up the new resume point and watched state.
  function closePlayer(): void {
    playing = null;
    getItem(id).then(
      (it) => (item = it),
      () => {}, // the page keeps its old data
    );
  }
  const resumeMs = $derived(item?.userData?.positionMs ?? 0);
  function play(fromStart: boolean): void {
    if (item) playing = { id: item.id, name: item.name, extra: false, fromStart };
  }

  const backdrop = $derived(item ? imageUrl(item, "backdrop", 1920) : undefined);
  const logo = $derived(item ? imageUrl(item, "logo", 800) : undefined);
  const poster = $derived(item ? imageUrl(item, "primary", 400) : undefined);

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
    {#if backdrop}<div class="backdrop" style:background-image={`url("${backdrop}")`}></div>{/if}
    {#if item.seriesId}
      <a class="crumb" href={href(`/item/${item.seriesId}`)}>Back to series</a>
    {/if}
    <header>
      {#if poster && item.kind !== "episode"}<img class="poster" src={poster} alt="" />{/if}
      <div>
        <h1>
          {#if logo}<img class="logo" src={logo} alt={item.name} />{:else}{item.name}{/if}
        </h1>
        {#if facts.length}<p class="facts">{facts.join("  ·  ")}</p>{/if}
      </div>
    </header>
    {#if poster && item.kind === "episode"}<img class="still" src={poster} alt="" />{/if}
    {#if item.kind === "movie" || item.kind === "episode"}
      <div class="play">
        <button class="primary" onclick={() => play(false)}>
          {resumeMs > 0 ? `Resume from ${clock(resumeMs)}` : "Play"}
        </button>
        {#if resumeMs > 0}
          <button onclick={() => play(true)}>Start over</button>
        {/if}
      </div>
    {/if}
    <UserDataButtons itemId={item.id} data={item.userData} folder={item.kind === "series" || item.kind === "season"} />

    {#if item.kind === "series"}
      <h2>Seasons</h2>
      <PosterGrid load={loadSeasons} />
    {:else if item.kind === "season"}
      <EpisodeList seasonId={item.id} />
    {:else}
      <StreamTable streams={item.streams} />
      {#if item.kind === "movie"}
        <ExtrasList movieId={item.id} onplay={(x) => (playing = { id: x.id, name: x.name, extra: true, fromStart: true })} />
      {/if}
      {#if item.path}<p class="path"><code>{item.path}</code></p>{/if}
    {/if}
  {:else}
    <div class="ghost"></div>
  {/if}
  {#if playing}
    {#key playing}
      <Player id={playing.id} name={playing.name} report={!playing.extra} fromStart={playing.fromStart} onclose={closePlayer} />
    {/key}
  {/if}
</main>

<style>
  main {
    position: relative;
    padding: 1.5rem 2rem;
    max-width: 72rem;
  }
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: -1;
    background-size: cover;
    background-position: center top;
    opacity: 0.22;
    mask-image: linear-gradient(#000 30%, transparent 85%);
  }
  header {
    display: flex;
    gap: 1.5rem;
    align-items: flex-end;
    margin-bottom: 1rem;
  }
  .poster {
    width: 10rem;
    aspect-ratio: 2 / 3;
    object-fit: cover;
    border-radius: 0.4rem;
    box-shadow: 0 6px 20px #0009;
  }
  .logo {
    max-width: min(26rem, 80vw);
    max-height: 7rem;
    display: block;
  }
  .still {
    width: min(32rem, 100%);
    aspect-ratio: 16 / 9;
    object-fit: cover;
    border-radius: 0.4rem;
    margin-bottom: 1rem;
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
  .play {
    display: flex;
    gap: 0.5rem;
    margin: 0 0 1rem;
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
