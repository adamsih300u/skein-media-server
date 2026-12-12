<script lang="ts">
  import type { Library, LibraryKind } from "../api/client";
  import { createLibrary, scanLibrary } from "../api/endpoints";
  import FolderPicker from "./FolderPicker.svelte";
  import LibrarySettings from "./LibrarySettings.svelte";
  import ScanBadge from "./ScanBadge.svelte";

  interface Props {
    libraries: Library[];
    refresh: () => Promise<void>;
  }
  const { libraries, refresh }: Props = $props();

  let name = $state("");
  let kind = $state<LibraryKind>("movies");
  let paths = $state<string[]>([]);
  let picker = $state<FolderPicker>();

  const addPath = (p: string): void => {
    if (!paths.includes(p)) paths = [...paths, p];
  };
  let error = $state<string | null>(null);
  let busy = $state(false);
  let open = $state<string | null>(null);

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      await createLibrary(name, kind, paths);
      name = "";
      paths = [];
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
  <div class="folders">
    <span>Folders</span>
    {#each paths as p (p)}
      <div class="picked">
        <code>{p}</code>
        <button type="button" aria-label={`Remove ${p}`} onclick={() => (paths = paths.filter((x) => x !== p))}>Remove</button>
      </div>
    {/each}
    <button type="button" onclick={() => picker?.show()}>Add a folder</button>
  </div>
  {#if error}<p class="error">{error}</p>{/if}
  <button class="primary" disabled={busy || paths.length === 0}>Add and scan</button>
</form>
<FolderPicker bind:this={picker} onpick={addPath} />

<style>
  .folders {
    display: grid;
    gap: 0.5rem;
    color: var(--muted);
    font-size: 0.9rem;
    justify-items: start;
  }
  .picked {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    color: var(--text, inherit);
  }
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
