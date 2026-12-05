<script lang="ts">
  import type { Playlist } from "../api/client";
  import { addToPlaylist, createPlaylist, listPlaylists } from "../api/musicEndpoints";

  interface Props {
    itemIds: string[];
  }
  const { itemIds }: Props = $props();

  let lists = $state<Playlist[] | null>(null);
  let note = $state("");

  async function open(): Promise<void> {
    note = "";
    lists = (await listPlaylists().catch(() => [])).filter((p) => p.canEdit);
  }

  async function add(p: Playlist): Promise<void> {
    note = (await addToPlaylist(p.id, itemIds).then(
      () => `Added to ${p.name}`,
      (e: unknown) => (e instanceof Error ? e.message : String(e)),
    ));
  }

  async function addNew(): Promise<void> {
    const name = prompt("New playlist name")?.trim();
    if (!name) return;
    note = await createPlaylist(name, itemIds).then(
      () => `Created ${name}`,
      (e: unknown) => (e instanceof Error ? e.message : String(e)),
    );
  }
</script>

<details ontoggle={(e) => (e.currentTarget as HTMLDetailsElement).open && void open()}>
  <summary title="Add to a playlist" aria-label="Add to a playlist">+</summary>
  <div class="menu">
    {#if note}<p role="status">{note}</p>{/if}
    {#each lists ?? [] as p (p.id)}
      <button class="link" onclick={() => add(p)}>{p.name}</button>
    {/each}
    <button class="link" onclick={addNew}>New playlist…</button>
  </div>
</details>

<style>
  details {
    position: relative;
  }
  summary {
    cursor: pointer;
    list-style: none;
    padding: 0 0.5rem;
    color: var(--muted);
  }
  .menu {
    position: absolute;
    right: 0;
    z-index: 20;
    min-width: 12rem;
    display: grid;
    gap: 0.25rem;
    padding: 0.5rem;
    background: var(--panel);
    border-radius: 0.4rem;
    box-shadow: 0 4px 16px #0006;
  }
  p {
    margin: 0;
    color: var(--muted);
    font-size: 0.8rem;
  }
  .link {
    text-align: left;
  }
</style>
