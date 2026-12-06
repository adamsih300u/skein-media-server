<script lang="ts">
  import type { MixDetail, MixInfo } from "../api/client";
  import { createPlaylist, getMix, listMixes } from "../api/musicEndpoints";
  import { music } from "../music/engine.svelte";
  import { trackEntry } from "../music/entries";
  import TrackList from "./TrackList.svelte";

  let mixes = $state<MixInfo[] | null>(null);
  let open = $state<MixDetail | null>(null);
  let note = $state<string | null>(null);
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));

  $effect(() => {
    listMixes().then((l) => void (mixes = l), fail);
  });

  async function show(id: string): Promise<void> {
    note = null;
    open = await getMix(id).catch((e: unknown) => (fail(e), null));
  }

  function play(): void {
    if (!open) return;
    if (music.shuffle) music.toggleShuffle(); // a mix is already in its own order
    music.play(open.items.map((t) => trackEntry(t, open!.name)), 0);
  }

  async function save(): Promise<void> {
    if (!open) return;
    const stamp = new Date().toLocaleDateString(undefined, { month: "short", day: "numeric" });
    await createPlaylist(`${open.name} (${stamp})`, open.items.map((t) => t.id)).then(
      (p) => void (note = `Saved as the playlist "${p.name}".`),
      fail,
    );
  }
</script>

{#if error}<p class="error">{error}</p>{/if}

{#if open}
  <p><button class="link" onclick={() => (open = null)}>← Mixes</button></p>
  <h2>{open.name}</h2>
  {#if open.description}<p class="muted">{open.description}</p>{/if}
  {#if open.items.length === 0}
    <p class="muted">Nothing fits this mix yet. Play some music and it will fill in.</p>
  {:else}
    <div class="actions">
      <button class="primary" onclick={play}>Play</button>
      <button onclick={() => void save()}>Save as playlist</button>
    </div>
    {#if note}<p class="muted">{note}</p>{/if}
    <TrackList tracks={open.items} line={open.name} />
  {/if}
{:else if mixes}
  <div class="grid">
    {#each mixes as m (m.id)}
      <button class="card" onclick={() => void show(m.id)}>
        <strong>{m.name}</strong>
        <span class="muted">{m.description}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
    gap: 1rem;
  }
  .card {
    display: grid;
    gap: 0.4rem;
    text-align: left;
    padding: 1.1rem 1.2rem;
    min-height: 7rem;
    border: 1px solid var(--line);
    border-radius: 0.8rem;
    background: color-mix(in srgb, var(--accent) 14%, var(--panel));
  }
  .card:hover {
    background: color-mix(in srgb, var(--accent) 26%, var(--panel));
  }
  .actions {
    display: flex;
    gap: 0.5rem;
    margin: 0.75rem 0;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
