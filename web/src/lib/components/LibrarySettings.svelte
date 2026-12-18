<script lang="ts">
  import type { ArtProvider, ArtStatus, LibraryKind, LibraryOptions, MetadataSource } from "../api/client";
  import { href } from "../router.svelte";
  import { getLibraryOptions, refreshLibraryArt, rescanLibraryMetadata, updateLibraryOptions } from "../api/endpoints";

  interface Props {
    libraryId: string;
    kind: LibraryKind;
    art: ArtStatus | undefined;
    onchange: () => void;
  }
  const { libraryId, kind, art, onchange }: Props = $props();

  // Provider order choices; the API takes an ordered list.
  const orders: { label: string; value: ArtProvider[] }[] = [
    { label: "TMDB, then fanart.tv", value: ["tmdb", "fanarttv"] },
    { label: "fanart.tv, then TMDB", value: ["fanarttv", "tmdb"] },
    { label: "TMDB only", value: ["tmdb"] },
    { label: "fanart.tv only", value: ["fanarttv"] },
  ];

  // Which side describes an item when both an .nfo file and TMDB can.
  const sources: { label: string; value: MetadataSource }[] = [
    { label: "NFO first, fill gaps from TMDB", value: "nfo_first" },
    { label: "TMDB first, fill gaps from NFO", value: "fetch_first" },
    { label: "NFO only (never ask TMDB)", value: "nfo_only" },
    { label: "TMDB only (ignore NFO text)", value: "fetch_only" },
  ];

  const timers: [number, string][] = [
    [0, "Off"],
    [15, "Every 15 minutes"],
    [60, "Every hour"],
    [360, "Every 6 hours"],
    [720, "Every 12 hours"],
    [1440, "Once a day"],
  ];

  let opts = $state<LibraryOptions | null>(null);
  let order = $state(0);
  let error = $state<string | null>(null);
  let saved = $state(false);
  let busy = $state(false);

  $effect(() => {
    void getLibraryOptions(libraryId).then((o) => {
      opts = o;
      order = Math.max(0, orders.findIndex((x) => x.value.join() === o.providers.join()));
    });
  });

  async function run(task: () => Promise<unknown>): Promise<void> {
    busy = true;
    error = null;
    saved = false;
    try {
      await task();
      saved = true;
      onchange();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  function save(e: SubmitEvent): void {
    e.preventDefault();
    if (!opts) return;
    const o = opts;
    void run(async () => {
      opts = await updateLibraryOptions(libraryId, {
        preferLocalArt: o.preferLocalArt,
        fetchMissingArt: o.fetchMissingArt,
        imageStore: o.imageStore,
        providers: orders[order]?.value ?? ["tmdb", "fanarttv"],
        language: o.language,
        readNfo: o.readNfo,
        metadataSource: o.metadataSource,
        scanIntervalMinutes: o.scanIntervalMinutes,
        homeRow: o.homeRow,
        trickplay: o.trickplay,
        markers: o.markers,
      });
    });
  }
</script>

{#if opts}
  <form class="options" onsubmit={save}>
    {#if kind === "videos"}
      <label class="check"><input type="checkbox" bind:checked={opts.homeRow} /> Show a Recently added row on Home</label>
    {/if}
    {#if kind === "movies" || kind === "shows" || kind === "videos"}
      <label class="check"><input type="checkbox" bind:checked={opts.trickplay} /> Make scrub previews (trickplay)</label>
      <label class="check"><input type="checkbox" bind:checked={opts.markers} /> Find intros and credits</label>
    {/if}
    <label>
      Timed scan
      <select bind:value={opts.scanIntervalMinutes}>
        {#each timers as [value, label] (value)}<option {value}>{label}</option>{/each}
        {#if !timers.some(([value]) => value === opts?.scanIntervalMinutes)}
          <option value={opts.scanIntervalMinutes}>Every {opts.scanIntervalMinutes} minutes</option>
        {/if}
      </select>
    </label>
    <p class="muted">
      Finds new and removed files. For changes at once, connect Sonarr, Radarr or Lidarr under <a href={href("/admin/keys")}>API keys</a>.
    </p>
    <label class="check"><input type="checkbox" bind:checked={opts.preferLocalArt} /> Prefer local art (poster.jpg, fanart.jpg)</label>
    <label class="check"><input type="checkbox" bind:checked={opts.fetchMissingArt} /> Fetch missing art online</label>
    <label class="check"><input type="checkbox" bind:checked={opts.readNfo} /> Read .nfo files (ids and descriptions)</label>
    <label>
      Save downloaded art
      <select bind:value={opts.imageStore}>
        <option value="central">In Skein's store (/config)</option>
        <option value="media">Next to the media files</option>
      </select>
    </label>
    <label>
      Providers
      <select bind:value={order}>
        {#each orders as o, i (o.label)}<option value={i}>{o.label}</option>{/each}
      </select>
    </label>
    <label>
      Descriptions (plot, genres, cast)
      <select bind:value={opts.metadataSource}>
        {#each sources as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
      </select>
    </label>
    <label>Language <input bind:value={opts.language} size="5" /></label>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="buttons">
      <button class="primary" disabled={busy}>Save</button>
      <button type="button" disabled={busy} onclick={() => run(() => refreshLibraryArt(libraryId, false))}>Fill missing art</button>
      <button type="button" disabled={busy} onclick={() => run(() => refreshLibraryArt(libraryId, true))}>Re-check all</button>
      <button type="button" disabled={busy} onclick={() => run(() => rescanLibraryMetadata(libraryId))}>Rescan metadata</button>
      {#if saved}<span class="muted">Done.</span>{/if}
    </div>
    {#if art}
      <p class="muted">
        Art: {art.state}, {art.itemsDone} items checked, {art.imagesSaved} images saved{art.error ? ` (${art.error})` : ""}
      </p>
    {/if}
  </form>
{/if}

<style>
  .options {
    display: grid;
    gap: 0.6rem;
    padding: 0.75rem 0 0.5rem;
    max-width: 30rem;
  }
  label {
    display: grid;
    gap: 0.3rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  label.check {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    color: inherit;
  }
  .buttons {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
