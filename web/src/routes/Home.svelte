<script lang="ts">
  import type { Item, Library } from "../lib/api/client";
  import { latestItems, listLibraries, resumeItems } from "../lib/api/endpoints";
  import Row from "../lib/components/Row.svelte";
  import LibraryTile from "../lib/components/LibraryTile.svelte";
  import { href } from "../lib/router.svelte";
  import { session } from "../lib/session.svelte";

  let libraries = $state<Library[]>([]);
  let resuming = $state<Item[]>([]);
  let recentMovies = $state<Item[]>([]);
  let recentEpisodes = $state<Item[]>([]);
  let loaded = $state(false);

  async function refresh(): Promise<void> {
    const recent = (kind: "movie" | "episode") => latestItems({ kinds: [kind], limit: 24 }).then((p) => p.items);
    [libraries, resuming, recentMovies, recentEpisodes] = await Promise.all([
      listLibraries(),
      resumeItems().then((p) => p.items),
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
        <LibraryTile {lib} admin={session.user?.isAdmin === true} onchange={() => void refresh()} />
      {/each}
    </nav>
    <Row title="Continue watching" items={resuming} />
    <Row title="Recently added movies" items={recentMovies} />
    <Row title="New episodes" items={recentEpisodes} />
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
  .empty {
    max-width: 30rem;
    margin: 10vh auto;
    text-align: center;
  }
</style>
