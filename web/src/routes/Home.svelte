<script lang="ts">
  import type { Item, Library } from "../lib/api/client";
  import { listItems, listLibraries } from "../lib/api/endpoints";
  import Row from "../lib/components/Row.svelte";
  import ScanBadge from "../lib/components/ScanBadge.svelte";
  import { href } from "../lib/router.svelte";
  import { session } from "../lib/session.svelte";

  let libraries = $state<Library[]>([]);
  let recentMovies = $state<Item[]>([]);
  let recentEpisodes = $state<Item[]>([]);
  let loaded = $state(false);

  async function refresh(): Promise<void> {
    const recent = (kind: "movie" | "episode") =>
      listItems({ kinds: [kind], sort: "dateAdded", desc: true, limit: 24 }).then((p) => p.items);
    [libraries, recentMovies, recentEpisodes] = await Promise.all([
      listLibraries(),
      recent("movie"),
      recent("episode"),
    ]);
    loaded = true;
  }

  // Poll while any library is scanning so new items appear on their own.
  const scanning = $derived(libraries.some((l) => l.scan?.state === "queued" || l.scan?.state === "running"));
  $effect(() => {
    void refresh();
  });
  $effect(() => {
    if (!scanning) return;
    const t = setInterval(() => void refresh(), 2000);
    return () => clearInterval(t);
  });
</script>

<main>
  {#if loaded && libraries.length === 0}
    <section class="empty">
      <h2>No libraries yet</h2>
      {#if session.user?.isAdmin}
        <p>Point Skein at your movies and shows to get started.</p>
        <a class="button primary" href={href("/admin")}>Add a library</a>
      {:else}
        <p>Ask an admin to add a library.</p>
      {/if}
    </section>
  {:else}
    <nav class="libraries">
      {#each libraries as lib (lib.id)}
        <a href={href(`/library/${lib.id}`)}>
          <strong>{lib.name}</strong>
          <span>{lib.itemCount} {lib.kind === "movies" ? "movies" : "shows"}</span>
          <ScanBadge scan={lib.scan} />
        </a>
      {/each}
    </nav>
    <Row title="Recently added movies" items={recentMovies} />
    <Row title="Recently added episodes" items={recentEpisodes} />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  .libraries {
    display: flex;
    gap: 1rem;
    flex-wrap: wrap;
    margin-bottom: 2rem;
  }
  .libraries a {
    display: grid;
    gap: 0.2rem;
    min-width: 11rem;
    padding: 0.9rem 1.1rem;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    background: var(--panel);
    color: inherit;
    text-decoration: none;
  }
  .libraries a:hover,
  .libraries a:focus-visible {
    border-color: var(--accent);
    outline: none;
  }
  .libraries span {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .empty {
    max-width: 30rem;
    margin: 10vh auto;
    text-align: center;
  }
</style>
