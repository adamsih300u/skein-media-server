<script lang="ts">
  import { untrack } from "svelte";
  import type { Library } from "../lib/api/client";
  import { listLibraries } from "../lib/api/endpoints";
  import AudiobookLibrary from "../lib/components/AudiobookLibrary.svelte";
  import CollectionsLibrary from "../lib/components/CollectionsLibrary.svelte";
  import MusicLibrary from "../lib/components/MusicLibrary.svelte";
  import TitleList from "../lib/components/TitleList.svelte";
  import VideoLibrary from "../lib/components/VideoLibrary.svelte";
  import type { TitleFilter } from "../lib/titleFilter";

  interface Props {
    id: string;
    /** The open folder of a videos library; empty is the top. */
    folder: string;
    /** The Genre panel's choice. */
    filter: TitleFilter;
  }
  const { id, folder, filter }: Props = $props();

  let library = $state<Library | null>(null);
  let total = $state<number | null>(null);
  let version = $state(0); // bump to reload the grid
  const reload = (): void => untrack(() => void version++);

  async function refreshLibrary(): Promise<void> {
    library = (await listLibraries()).find((l) => l.id === id) ?? null;
  }
  $effect(() => {
    void refreshLibrary();
  });

  // While a scan runs, items arrive in batches. Reload a short grid on its
  // own; on a long one, offer the new items so scrolling never jumps. A
  // narrowed list can't be compared with the library's count.
  const scanning = $derived(library?.scan?.state === "queued" || library?.scan?.state === "running");
  const narrowed = $derived(filter.genre !== undefined || filter.collectionId !== undefined);
  const fresh = $derived(library && total !== null && !narrowed ? Math.max(library.itemCount - total, 0) : 0);
  $effect(() => {
    if (!scanning) return;
    const t = setInterval(() => void refreshLibrary(), 3000);
    return () => {
      clearInterval(t);
      reload(); // scan ended or page left: pick up the final batch
    };
  });
  $effect(() => {
    if (fresh > 0 && (total ?? 0) < 120) reload();
  });
</script>

{#if !library}
  <!-- the type decides the page -->
{:else if library.kind === "music"}
  <MusicLibrary {library} />
{:else if library.kind === "audiobooks"}
  <AudiobookLibrary {library} />
{:else if library.kind === "videos"}
  <VideoLibrary {library} {folder} />
{:else if library.kind === "collections"}
  <CollectionsLibrary {library} />
{:else}
  <TitleList
    name={library.name}
    scope={{ libraryId: id }}
    path={`/library/${id}`}
    {filter}
    {version}
    bind:total
    empty="This library is empty. If a scan is running, items will appear shortly."
  >
    {#snippet note()}
      {#if fresh > 0}<button class="fresh" onclick={reload}>{fresh} new, show</button>{/if}
    {/snippet}
  </TitleList>
{/if}

<style>
  .fresh {
    font-size: 0.8rem;
  }
</style>
