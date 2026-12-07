<script lang="ts">
  import type { Library } from "../api/client";
  import { listItems } from "../api/endpoints";
  import MixesPanel from "./MixesPanel.svelte";
  import PlaylistsPanel from "./PlaylistsPanel.svelte";
  import PosterGrid from "./PosterGrid.svelte";
  import RadioPanel from "./RadioPanel.svelte";

  interface Props {
    library: Library;
  }
  const { library }: Props = $props();

  const tabs = ["albums", "artists", "playlists", "radio", "mixes"] as const;
  type Tab = (typeof tabs)[number];
  let tab = $state<Tab>("albums");

  const loadArtists = $derived((offset: number, limit: number) =>
    listItems({ libraryId: library.id, kinds: ["artist"], sort: "name", offset, limit }),
  );
  const loadAlbums = $derived((offset: number, limit: number) =>
    listItems({ libraryId: library.id, kinds: ["album"], sort: "name", offset, limit }),
  );
</script>

<main>
  <h1>{library.name}</h1>
  <nav aria-label="Music sections">
    {#each tabs as t (t)}
      <button class:on={tab === t} aria-current={tab === t} onclick={() => (tab = t)}>{t[0]?.toUpperCase()}{t.slice(1)}</button>
    {/each}
  </nav>
  {#if tab === "mixes"}
    <MixesPanel />
  {:else if tab === "artists"}
    <PosterGrid square load={loadArtists} empty="No artists yet. If a scan is running, they will appear shortly." />
  {:else if tab === "albums"}
    <PosterGrid square load={loadAlbums} empty="No albums yet." />
  {:else if tab === "playlists"}
    <PlaylistsPanel />
  {:else}
    <RadioPanel />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
  }
  h1 {
    margin: 0 0 1rem;
    font-size: 1.5rem;
  }
  nav {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1.25rem;
  }
  nav button.on {
    background: var(--accent);
    color: var(--accent-text);
  }
</style>
