<script lang="ts">
  import type { Item, ItemDetail } from "../lib/api/client";
  import { getItem, listItems } from "../lib/api/endpoints";
  import { createParty } from "../lib/api/partyEndpoints";
  import { books } from "../lib/books/engine.svelte";
  import BookSection from "../lib/components/BookSection.svelte";
  import CastList from "../lib/components/CastList.svelte";
  import EpisodeList from "../lib/components/EpisodeList.svelte";
  import ExtrasList from "../lib/components/ExtrasList.svelte";
  import ItemHero from "../lib/components/ItemHero.svelte";
  import ItemSynopsis from "../lib/components/ItemSynopsis.svelte";
  import MusicSection from "../lib/components/MusicSection.svelte";
  import Player from "../lib/components/Player.svelte";
  import PosterGrid from "../lib/components/PosterGrid.svelte";
  import StreamTable from "../lib/components/StreamTable.svelte";
  import VersionList from "../lib/components/VersionList.svelte";
  import { bytes, episodeCode } from "../lib/format";
  import { imageUrl } from "../lib/images";
  import { href, router } from "../lib/router.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  /** What is playing: the item itself, or one of its extras. */
  interface Playing {
    id: string;
    name: string;
    detail?: string | undefined;
    logo?: string | undefined;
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

  // Picks up changes: a new resume point, watched state or an admin's edit.
  function reload(): void {
    getItem(id).then(
      (it) => (item = it),
      () => {}, // the page keeps its old data
    );
  }
  function closePlayer(): void {
    playing = null;
    reload();
  }

  // Moves straight on to the following episode, from its start.
  function playNext(next: Item): void {
    playing = { id: next.id, name: next.name, detail: episodeCode(next), logo: imageUrl(next, "logo", 600), extra: false, fromStart: true };
  }

  function play(fromStart: boolean): void {
    if (!item) return;
    if (item.kind === "book") {
      void books.open(item, fromStart);
      return;
    }
    const detail = item.kind === "episode" ? episodeCode(item) : item.year ? String(item.year) : undefined;
    playing = { id: item.id, name: item.name, detail, logo: imageUrl(item, "logo", 600), extra: false, fromStart };
  }

  // Opens a room for this title and goes to it, where its link can be shared.
  async function watchTogether(): Promise<void> {
    if (!item) return;
    try {
      const room = await createParty(item.id);
      router.go(href(`/party/${room.id}`));
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  const backdrop = $derived(item ? imageUrl(item, "backdrop", 1920) : undefined);
  const loadSeasons = $derived((offset: number, limit: number) =>
    listItems({ parentId: id, sort: "index", offset, limit }),
  );
  const playable = $derived(item?.kind === "movie" || item?.kind === "episode");
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if item}
    {#if backdrop}<div class="backdrop" style:background-image={`url("${backdrop}")`}></div>{/if}
    <ItemHero {item} onplay={play} onedited={reload} />
    {#if item.kind === "movie" || item.kind === "episode"}
      <p><button onclick={() => void watchTogether()}>Watch together</button></p>
    {/if}
    <ItemSynopsis meta={item.metadata} />

    {#if item.kind === "artist" || item.kind === "album" || item.kind === "track"}
      <MusicSection {item} />
    {:else if item.kind === "author" || item.kind === "book"}
      <BookSection {item} />
    {:else if item.kind === "series"}
      <h2>Seasons</h2>
      <PosterGrid load={loadSeasons} />
    {:else if item.kind === "season"}
      <EpisodeList seasonId={item.id} />
    {/if}
    {#if item.kind === "movie"}
      <ExtrasList movieId={item.id} onplay={(x) => (playing = { id: x.id, name: x.name, extra: true, fromStart: true })} />
    {/if}
    {#if item.metadata}<CastList cast={item.metadata.cast} />{/if}
    {#if playable}
      <details>
        <summary>Details{item.container ? ` · ${item.container.toUpperCase()}` : ""}{item.sizeBytes ? ` · ${bytes(item.sizeBytes)}` : ""}</summary>
        {#if item.versions}<VersionList versions={item.versions} />{/if}
        <StreamTable streams={item.streams} />
        {#if item.path}<p class="path"><code>{item.path}</code></p>{/if}
      </details>
    {/if}
  {:else}
    <div class="ghost"></div>
  {/if}
  {#if playing}
    {#key playing}
      <Player id={playing.id} name={playing.name} detail={playing.detail} logo={playing.logo} fromStart={playing.fromStart} onnext={playing.extra ? undefined : playNext} onclose={closePlayer} />
    {/key}
  {/if}
</main>

<style>
  main {
    position: relative;
    padding: 1.5rem 2rem 3rem;
    max-width: 72rem;
    margin: 0 auto;
  }
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: -1;
    background-size: cover;
    background-position: center top;
    opacity: 0.4;
    mask-image: linear-gradient(#000 20%, transparent 75%);
  }
  h2 {
    font-size: 1.1rem;
  }
  details {
    margin-top: 2rem;
    color: var(--muted);
  }
  summary {
    cursor: pointer;
    font-size: 0.9rem;
  }
  .path {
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
