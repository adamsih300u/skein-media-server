<script lang="ts">
  import type { Podcast, PodcastEpisode } from "../lib/api/client";
  import { getPodcast, listPodcastEpisodes, setPodcastKeep, unfollowPodcast } from "../lib/api/podcastEndpoints";
  import { clock, duration } from "../lib/format";
  import { podcasts } from "../lib/podcasts/engine.svelte";
  import { router, href } from "../lib/router.svelte";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  const PAGE = 50;
  let feed = $state<Podcast | null>(null);
  let episodes = $state<PodcastEpisode[]>([]);
  let more = $state(false);
  let error = $state<string | null>(null);

  const message = (e: unknown): string => (e instanceof Error ? e.message : String(e));

  async function load(offset: number): Promise<void> {
    const page = await listPodcastEpisodes(id, offset, PAGE);
    episodes = offset === 0 ? page : [...episodes, ...page];
    more = page.length === PAGE;
  }

  $effect(() => {
    Promise.all([getPodcast(id), load(0)]).then(
      ([f]) => (feed = f),
      (e: unknown) => (error = message(e)),
    );
  });

  // The bar saves your place as you listen; show it here as it moves.
  const playing = $derived(podcasts.episode?.id);

  function status(e: PodcastEpisode): string {
    if (e.id === playing) return podcasts.paused ? "Paused" : "Playing";
    if (e.played) return "Played";
    return e.positionMs > 0 ? `${clock(e.positionMs)} in` : "";
  }

  const KEEP_CHOICES = [3, 5, 10, 25, 50, 100];
  const keepChoices = $derived(feed && !KEEP_CHOICES.includes(feed.keepLatest) ? [...KEEP_CHOICES, feed.keepLatest].sort((a, b) => a - b) : KEEP_CHOICES);

  async function changeKeep(e: Event): Promise<void> {
    try {
      feed = await setPodcastKeep(id, Number((e.currentTarget as HTMLSelectElement).value));
    } catch (err) {
      error = message(err);
    }
  }

  async function unfollow(): Promise<void> {
    if (!feed || !confirm(`Stop following ${feed.title || "this podcast"}? Your place in its episodes is forgotten.`)) return;
    try {
      await unfollowPodcast(id);
      router.go(href("/podcasts"));
    } catch (e) {
      error = message(e);
    }
  }
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if feed}
    <h1>{feed.title || feed.url}</h1>
    <p class="muted">{feed.author}</p>
    {#if feed.error}<p class="error">Last refresh failed: {feed.error}</p>{/if}
    {#if feed.description}<p class="about">{feed.description}</p>{/if}
    <p class="muted">
      Keep the latest
      <select value={feed.keepLatest} onchange={(e) => void changeKeep(e)} aria-label="Episodes to keep downloaded">
        {#each keepChoices as n (n)}<option value={n}>{n}</option>{/each}
      </select>
      episodes downloaded. <button class="link" onclick={() => void unfollow()}>Unfollow</button>
    </p>
    <ul>
      {#each episodes as e (e.id)}
        <li class:played={e.played}>
          <button class="play" onclick={() => void podcasts.open(feed!, e)} aria-label="Play {e.title}">{e.id === playing && !podcasts.paused ? "❚❚" : "▶"}</button>
          <div class="text">
            <strong>{e.title}</strong>
            <span class="muted">{new Date(e.publishedAt).toLocaleDateString()}{e.durationMs ? ` · ${duration(e.durationMs)}` : ""}{status(e) ? ` · ${status(e)}` : ""}</span>
          </div>
        </li>
      {/each}
    </ul>
    {#if more}<button onclick={() => void load(episodes.length).catch((e: unknown) => (error = message(e)))}>More episodes</button>{/if}
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
    max-width: 48rem;
  }
  h1 {
    margin: 0;
    font-size: 1.5rem;
  }
  .about {
    max-height: 7rem;
    overflow: auto;
    white-space: pre-line;
  }
  ul {
    list-style: none;
    padding: 0;
  }
  li {
    display: flex;
    gap: 0.8rem;
    align-items: center;
    padding: 0.6rem 0;
    border-bottom: 1px solid var(--line);
  }
  li.played .text {
    opacity: 0.6;
  }
  .text {
    display: grid;
    min-width: 0;
  }
  .play {
    flex: none;
    width: 2.4rem;
    height: 2.4rem;
    border-radius: 50%;
  }
  .error {
    color: var(--error);
  }
</style>
