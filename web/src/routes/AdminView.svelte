<script lang="ts">
  import type { Library, LibraryKind } from "../lib/api/client";
  import { createLibrary, getSystemInfo, listLibraries, scanLibrary } from "../lib/api/endpoints";
  import ScanBadge from "../lib/components/ScanBadge.svelte";
  import ServerCard from "../lib/components/ServerCard.svelte";

  let libraries = $state<Library[]>([]);
  let name = $state("");
  let kind = $state<LibraryKind>("movies");
  let paths = $state("");
  let error = $state<string | null>(null);
  let busy = $state(false);
  const info = getSystemInfo();

  async function refresh(): Promise<void> {
    libraries = await listLibraries();
  }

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

  const active = $derived(libraries.some((l) => l.scan?.state === "queued" || l.scan?.state === "running"));
  $effect(() => {
    void refresh();
  });
  $effect(() => {
    if (!active) return;
    const t = setInterval(() => void refresh(), 1500);
    return () => clearInterval(t);
  });
</script>

<main>
  <h1>Libraries</h1>
  <table>
    <tbody>
      {#each libraries as lib (lib.id)}
        <tr>
          <td><strong>{lib.name}</strong><br /><span class="muted">{lib.kind}</span></td>
          <td class="muted">{lib.paths.join(", ")}</td>
          <td>{lib.itemCount}</td>
          <td><ScanBadge scan={lib.scan} /></td>
          <td><button onclick={() => scan(lib.id)}>Scan</button></td>
        </tr>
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
      </select>
    </label>
    <label>
      Folders (one per line, as the server sees them)
      <textarea bind:value={paths} required rows="3" placeholder="/media/movies"></textarea>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <button class="primary" disabled={busy}>Add and scan</button>
  </form>

  <h2>Server</h2>
  {#await info then server}<ServerCard {server} />{/await}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
    max-width: 56rem;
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
