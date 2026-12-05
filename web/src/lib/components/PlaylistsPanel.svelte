<script lang="ts">
  import type { Playlist, PlaylistDetail } from "../api/client";
  import { createPlaylist, deletePlaylist, getPlaylist, listPlaylists, removeFromPlaylist } from "../api/musicEndpoints";
  import { music } from "../music/engine.svelte";
  import { trackEntry } from "../music/entries";
  import { duration } from "../format";
  import TrackList from "./TrackList.svelte";

  let lists = $state<Playlist[]>([]);
  let open = $state<PlaylistDetail | null>(null);
  let name = $state("");
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));
  const refresh = (): Promise<void> => listPlaylists().then((l) => void (lists = l), fail);

  $effect(() => void refresh());

  async function show(id: string): Promise<void> {
    open = await getPlaylist(id).catch((e: unknown) => (fail(e), null));
  }

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    const n = name.trim();
    if (!n) return;
    await createPlaylist(n).then(() => ((name = ""), refresh()), fail);
  }

  async function drop(p: Playlist): Promise<void> {
    if (!confirm(`Delete "${p.name}"?`)) return;
    await deletePlaylist(p.id).then(() => ((open = null), refresh()), fail);
  }

  async function removeAt(i: number): Promise<void> {
    const entry = open?.entries[i];
    if (!open || !entry) return;
    await removeFromPlaylist(open.playlist.id, entry.entryId).then(() => show(open!.playlist.id), fail);
  }

  function playAll(shuffle: boolean): void {
    if (!open) return;
    if (music.shuffle !== shuffle) music.toggleShuffle();
    music.play(open.entries.map((e) => trackEntry(e.item, open!.playlist.name)), 0);
  }
</script>

{#if error}<p class="error">{error}</p>{/if}

{#if open}
  <p><button class="link" onclick={() => (open = null)}>← Playlists</button></p>
  <h2>{open.playlist.name}</h2>
  <p class="muted">{open.playlist.mine ? "Yours" : `By ${open.playlist.ownerName}`} · {open.entries.length} tracks · {duration(open.playlist.durationMs)}</p>
  <div class="actions">
    <button class="primary" onclick={() => playAll(false)}>Play</button>
    <button onclick={() => playAll(true)}>Shuffle</button>
    {#if open.playlist.mine}<button onclick={() => open && drop(open.playlist)}>Delete</button>{/if}
  </div>
  <TrackList tracks={open.entries.map((e) => e.item)} line={open.playlist.name} onremove={open.playlist.canEdit ? removeAt : undefined} />
{:else}
  <form onsubmit={add}>
    <input bind:value={name} placeholder="New playlist" aria-label="New playlist name" />
    <button>Create</button>
  </form>
  {#each lists as p (p.id)}
    <button class="row" onclick={() => show(p.id)}>
      <strong>{p.name}</strong>
      <span class="muted">{p.trackCount} tracks · {p.mine ? "yours" : p.ownerName}</span>
    </button>
  {:else}
    <p class="muted">No playlists yet.</p>
  {/each}
{/if}

<style>
  form,
  .actions {
    display: flex;
    gap: 0.5rem;
    margin: 0.75rem 0;
  }
  .row {
    display: flex;
    justify-content: space-between;
    width: 100%;
    background: none;
    text-align: left;
    padding: 0.6rem 0.5rem;
  }
  .row:hover {
    background: var(--panel);
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
