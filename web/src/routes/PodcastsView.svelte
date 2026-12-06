<script lang="ts">
  import type { Podcast } from "../lib/api/client";
  import { followPodcast, listPodcasts } from "../lib/api/podcastEndpoints";
  import { href } from "../lib/router.svelte";

  let feeds = $state<Podcast[] | null>(null);
  let url = $state("");
  let busy = $state(false);
  let error = $state<string | null>(null);

  const message = (e: unknown): string => (e instanceof Error ? e.message : String(e));

  $effect(() => {
    listPodcasts().then(
      (list) => (feeds = list),
      (e: unknown) => (error = message(e)),
    );
  });

  async function follow(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      const p = await followPodcast(url.trim());
      feeds = [...(feeds ?? []).filter((f) => f.id !== p.id), p].sort((a, b) => a.title.localeCompare(b.title));
      url = "";
    } catch (err) {
      error = message(err);
    } finally {
      busy = false;
    }
  }
</script>

<main>
  <h1>Podcasts</h1>
  <form onsubmit={follow}>
    <input type="url" bind:value={url} required maxlength="2000" placeholder="Feed address (https://…)" aria-label="Podcast feed address" />
    <button disabled={busy || !url.trim()}>{busy ? "Checking…" : "Follow"}</button>
  </form>
  {#if error}<p class="error">{error}</p>{/if}
  {#if feeds && feeds.length === 0}
    <p class="muted">You follow no podcasts yet. Paste a feed address above.</p>
  {/if}
  <ul>
    {#each feeds ?? [] as f (f.id)}
      <li>
        <a href={href(`/podcast/${f.id}`)}>
          <strong>{f.title || f.url}</strong>
          <span class="muted">{f.author}</span>
          {#if f.error}<span class="error">{f.error}</span>{/if}
        </a>
        {#if f.unplayed > 0}<span class="badge">{f.unplayed} new</span>{/if}
      </li>
    {/each}
  </ul>
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
    max-width: 48rem;
  }
  h1 {
    margin: 0 0 1rem;
    font-size: 1.5rem;
  }
  form {
    display: flex;
    gap: 0.5rem;
  }
  form input {
    flex: 1;
  }
  ul {
    list-style: none;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    border-bottom: 1px solid var(--line);
  }
  li a {
    display: grid;
    padding: 0.7rem 0;
    color: inherit;
    text-decoration: none;
    min-width: 0;
  }
  .badge {
    color: var(--accent, #7aa2ff);
    font-size: 0.85rem;
    white-space: nowrap;
  }
  .error {
    color: var(--error);
  }
</style>
