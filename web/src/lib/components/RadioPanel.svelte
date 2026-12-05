<script lang="ts">
  import type { Station } from "../api/client";
  import { createStation, deleteStation, listStations } from "../api/musicEndpoints";
  import { music } from "../music/engine.svelte";
  import { stationEntry } from "../music/entries";
  import { session } from "../session.svelte";

  let stations = $state<Station[]>([]);
  let name = $state("");
  let url = $state("");
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));
  const refresh = (): Promise<void> => listStations().then((l) => void (stations = l), fail);
  $effect(() => void refresh());

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    error = null;
    await createStation({ name: name.trim(), streamUrl: url.trim() }).then(() => ((name = url = ""), refresh()), fail);
  }

  async function drop(s: Station): Promise<void> {
    error = null;
    await deleteStation(s.id).then(refresh, fail);
  }

  const mayDelete = (s: Station): boolean => !s.shared || session.user?.isAdmin === true;
</script>

{#if error}<p class="error">{error}</p>{/if}
<form onsubmit={add}>
  <input bind:value={name} required placeholder="Station name" aria-label="Station name" />
  <input bind:value={url} required type="url" placeholder="https://stream.example.com/live" aria-label="Stream address" />
  <button>Add</button>
</form>
{#each stations as s (s.id)}
  <div class="row">
    <button class="play" onclick={() => music.play([stationEntry(s)])}>
      <strong>{s.name}</strong>
      <span class="muted">{s.shared ? "Shared" : "Yours"}{s.tags.length ? ` · ${s.tags.join(", ")}` : ""}</span>
    </button>
    {#if mayDelete(s)}<button class="link" onclick={() => drop(s)} aria-label="Remove {s.name}">✕</button>{/if}
  </div>
{:else}
  <p class="muted">No stations yet. Add one with its stream address.</p>
{/each}

<style>
  form {
    display: flex;
    gap: 0.5rem;
    margin: 0.75rem 0;
    flex-wrap: wrap;
  }
  form input:last-of-type {
    flex: 1;
    min-width: 14rem;
  }
  .row {
    display: flex;
    align-items: center;
  }
  .play {
    flex: 1;
    display: flex;
    justify-content: space-between;
    background: none;
    text-align: left;
    padding: 0.6rem 0.5rem;
  }
  .play:hover {
    background: var(--panel);
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
