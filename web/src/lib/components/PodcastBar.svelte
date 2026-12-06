<script lang="ts">
  import { podcasts } from "../podcasts/engine.svelte";
  import { href } from "../router.svelte";
  import SpokenBar from "./SpokenBar.svelte";

  // No artwork: a feed's picture lives on someone else's server, and loading
  // it would tell that server who is listening.
  const episode = $derived(podcasts.episode);
  const feed = $derived(podcasts.feed);
</script>

{#if episode && feed}
  <SpokenBar
    player={podcasts}
    label="Podcast player"
    title={episode.title}
    href={href(`/podcast/${feed.id}`)}
    line={feed.title}
    onstep={undefined}
  />
{/if}
