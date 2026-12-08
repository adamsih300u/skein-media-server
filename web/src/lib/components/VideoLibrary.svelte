<script lang="ts">
  import type { FolderList, Library, SortField } from "../api/client";
  import { listFolders } from "../api/editEndpoints";
  import { listItems } from "../api/endpoints";
  import { href } from "../router.svelte";
  import { session } from "../session.svelte";
  import FolderTags from "./FolderTags.svelte";
  import PosterGrid from "./PosterGrid.svelte";

  // A videos library, shown as its folders are on disk (ADR 0029).
  interface Props {
    library: Library;
    folder: string;
  }
  const { library, folder }: Props = $props();

  const sorts: { value: SortField; label: string; desc: boolean }[] = [
    { value: "name", label: "Name", desc: false },
    { value: "dateAdded", label: "Recently added", desc: true },
    { value: "year", label: "Year", desc: true },
  ];
  let sort = $state<SortField>("name");
  let list = $state<FolderList | null>(null);
  let videos = $state<number | null>(null);
  let error = $state<string | null>(null);
  let version = $state(0);

  const link = (path: string): string => href(`/library/${library.id}${path ? `?folder=${encodeURIComponent(path)}` : ""}`);
  const crumbs = $derived(
    folder.split("/").filter(Boolean).map((name, i, all) => ({ name, path: all.slice(0, i + 1).join("/") })),
  );

  $effect(() => {
    void version;
    const [id, path] = [library.id, folder];
    list = null;
    error = null;
    listFolders(id, path).then(
      (next) => {
        if (id === library.id && path === folder) list = next;
      },
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  const load = $derived.by(() => {
    void version;
    const [libraryId, path, field] = [library.id, folder, sort];
    const desc = sorts.find((s) => s.value === field)?.desc ?? false;
    videos = null;
    return async (offset: number, limit: number) => {
      const page = await listItems({ libraryId, folder: path, sort: field, desc, offset, limit });
      videos = page.total;
      return page;
    };
  });
</script>

<main>
  <header>
    <h1><a href={link("")}>{library.name}</a></h1>
    {#each crumbs as c (c.path)}<span class="crumb">/ <a href={link(c.path)}>{c.name}</a></span>{/each}
    <div class="tools">
      {#if session.user?.isAdmin && list}
        <FolderTags libraryId={library.id} {folder} tags={list.tags ?? []} onsaved={() => version++} />
      {/if}
      <label>
        Sort
        <select bind:value={sort}>
          {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
        </select>
      </label>
    </div>
  </header>
  {#if error}<p class="error">{error}</p>{/if}
  {#if list?.folders.length}
    <ul>
      {#each list.folders as f (f.folder)}
        <li><a href={link(f.folder)}><strong>{f.name}</strong><span>{f.count}</span></a></li>
      {/each}
    </ul>
  {/if}
  <PosterGrid wide withYear {load} empty={list?.folders.length ? "" : "This folder is empty. If a scan is running, videos will appear shortly."} />
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  header {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.5rem;
    margin-bottom: 1.25rem;
  }
  h1 {
    margin: 0;
    font-size: 1.5rem;
  }
  a {
    color: inherit;
    text-decoration: none;
  }
  .crumb {
    color: var(--muted);
  }
  .tools {
    margin-left: auto;
    display: flex;
    gap: 1rem;
    align-items: center;
    color: var(--muted);
    font-size: 0.85rem;
  }
  label {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
  ul {
    list-style: none;
    margin: 0 0 1.5rem;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
    gap: 0.75rem;
  }
  li a {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.9rem 1rem;
    border-radius: 0.4rem;
    background: var(--panel);
  }
  li a:hover,
  li a:focus-visible {
    box-shadow: 0 0 0 2px var(--accent);
  }
  li span {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
