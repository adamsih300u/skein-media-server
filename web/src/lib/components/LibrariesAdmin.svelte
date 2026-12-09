<script lang="ts">
  import type { Library, LibraryKind } from "../api/client";
  import { createLibrary, scanLibrary } from "../api/endpoints";
  import LibrarySettings from "./LibrarySettings.svelte";
  import ScanBadge from "./ScanBadge.svelte";

  interface Props {
    libraries: Library[];
    refresh: () => Promise<void>;
  }
  const { libraries, refresh }: Props = $props();

  let name = $state("");
  let kind = $state<LibraryKind>("movies");
  let paths = $state("");
  let error = $state<string | null>(null);
  let busy = $state(false);
  let open = $state<string | null>(null);

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      const list = paths.split("\n").map((p) => p.trim()).filter(Boolean);
      await createLibrary(name, kind, list);
      name = "";
      paths = "";
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  async function scan(id: string): Promise<void> {
    await scanLibrary(id);
    await refresh();
  }
</script>

<table>
  <tbody>
    {#each libraries as lib (lib.id)}
      <tr>
        <td><strong>{lib.name}</strong><br /><span class="muted">{lib.kind}</span></td>
        <td class="muted">{lib.paths.join(", ")}</td>
        <td>{lib.itemCount}</td>
        <td><ScanBadge scan={lib.scan} /></td>
        <td class="actions">
          <button onclick={() => scan(lib.id)}>Scan</button>
          <button onclick={() => (open = open === lib.id ? null : lib.id)}>Settings</button>
        </td>
      </tr>
      {#if open === lib.id}
        <tr>
          <td colspan="5"><LibrarySettings libraryId={lib.id} kind={lib.kind} art={lib.art} onchange={refresh} /></td>
        </tr>
      {/if}
    {/each}
  </tbody>
</table>

<h2>Add a library</h2>
<form onsubmit={add}>
  <label>Name <input bind:value={name} required placeholder="Movies" /></label>
  <label>
    Type
    <select bind:value={kind}>
      <option value="movies">Movies</option>
      <option value="shows">Shows</option>
      <option value="music">Music</option>
      <option value="videos">Videos</option>
    </select>
  </label>
  <label>
    Folders (one per line, as the server sees them)
    <textarea bind:value={paths} required rows="3" placeholder="/media/movies"></textarea>
  </label>
  {#if error}<p class="error">{error}</p>{/if}
  <button class="primary" disabled={busy}>Add and scan</button>
</form>

<style>
  table {
    width: 100%;
    border-collapse: collapse;
  }
  td {
    padding: 0.6rem 0.75rem 0.6rem 0;
    border-bottom: 1px solid var(--line);
    vertical-align: top;
  }
  .actions {
    white-space: nowrap;
  }
  form {
    display: grid;
    gap: 1rem;
    max-width: 28rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
