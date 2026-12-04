<script lang="ts">
  import type { Library, LibraryKind } from "../lib/api/client";
  import { createLibrary, getSystemInfo, listLibraries, scanLibrary } from "../lib/api/endpoints";
  import Attribution from "../lib/components/Attribution.svelte";
  import LibraryArt from "../lib/components/LibraryArt.svelte";
  import ScanBadge from "../lib/components/ScanBadge.svelte";
  import ServerCard from "../lib/components/ServerCard.svelte";
  import UsersAdmin from "../lib/components/UsersAdmin.svelte";

  let libraries = $state<Library[]>([]);
  let name = $state("");
  let kind = $state<LibraryKind>("movies");
  let paths = $state("");
  let error = $state<string | null>(null);
  let busy = $state(false);
  let open = $state<string | null>(null);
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

  const busyStates = ["queued", "running"];
  const active = $derived(
    libraries.some((l) => busyStates.includes(l.scan?.state ?? "") || busyStates.includes(l.art?.state ?? "")),
  );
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
          <td class="actions">
            <button onclick={() => scan(lib.id)}>Scan</button>
            <button onclick={() => (open = open === lib.id ? null : lib.id)}>Art</button>
          </td>
        </tr>
        {#if open === lib.id}
          <tr>
            <td colspan="5"><LibraryArt libraryId={lib.id} art={lib.art} onchange={refresh} /></td>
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
      </select>
    </label>
    <label>
      Folders (one per line, as the server sees them)
      <textarea bind:value={paths} required rows="3" placeholder="/media/movies"></textarea>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <button class="primary" disabled={busy}>Add and scan</button>
  </form>

  <UsersAdmin {libraries} />

  <h2>Server</h2>
  {#await info then server}
    <ServerCard {server} />
    <Attribution providers={server.providers} />
  {/await}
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
