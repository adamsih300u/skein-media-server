<script lang="ts">
  import type { Item, ItemDetail } from "../api/client";
  import { listItems } from "../api/endpoints";
  import { getRadio } from "../api/musicEndpoints";
  import { music } from "../music/engine.svelte";
  import { trackEntry } from "../music/entries";
  import PosterGrid from "./PosterGrid.svelte";
  import TrackList from "./TrackList.svelte";

  // What an artist, album or track page adds under the hero: albums for an
  // artist, the track list for an album, and Play and Shuffle on both.
  interface Props {
    item: ItemDetail;
  }
  const { item }: Props = $props();

  let tracks = $state<Item[]>([]);
  const line = $derived(item.music ? [item.music.artist, item.music.album].filter(Boolean).join(" · ") : item.name);
  const art = $derived({ id: item.id, ...(item.imageTags ? { imageTags: item.imageTags } : {}) });

  // An artist's tracks come back through the artist link, an album's through its own.
  $effect(() => {
    tracks = [];
    if (item.kind === "track") return;
    const q = item.kind === "album" ? { parentId: item.id } : { seriesId: item.id };
    void listItems({ ...q, kinds: ["track"], sort: "index", limit: 500 }).then((p) => (tracks = p.items));
  });

  const loadAlbums = $derived((offset: number, limit: number) =>
    listItems({ seriesId: item.id, kinds: ["album"], sort: "year", desc: true, offset, limit }),
  );

  function start(shuffle: boolean): void {
    if (music.shuffle !== shuffle) music.toggleShuffle();
    const list = item.kind === "track" ? [trackEntry(item, line, art)] : tracks.map((t) => trackEntry(t, line, art));
    music.play(list, 0);
  }

  // Music like this: the seed plays first, then a fresh draw of similar tracks.
  async function startRadio(): Promise<void> {
    const mix = await getRadio(item.id);
    const seed = item.kind === "track" ? [trackEntry(item, line, art)] : [];
    if (music.shuffle) music.toggleShuffle();
    music.play([...seed, ...mix.items.map((t) => trackEntry(t, mix.name))], 0);
  }
</script>

<div class="actions">
  <button class="primary" onclick={() => start(false)}>Play</button>
  {#if item.kind !== "track"}<button onclick={() => start(true)}>Shuffle</button>{/if}
  <button onclick={() => void startRadio()}>Start radio</button>
</div>

{#if item.kind === "artist"}
  <h2>Albums</h2>
  <PosterGrid square load={loadAlbums} empty="No albums are visible to you." />
{:else if item.kind === "album"}
  <TrackList {tracks} {line} {art} />
{/if}

<style>
  .actions {
    display: flex;
    gap: 0.75rem;
    margin: 1rem 0;
  }
</style>
