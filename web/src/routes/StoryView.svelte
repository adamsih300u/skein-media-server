<script lang="ts">
  import type { Wrapped } from "../lib/api/client";
  import { getWrapped } from "../lib/api/wrappedEndpoints";
  import SlideView from "../lib/components/story/SlideView.svelte";
  import StoryAudio from "../lib/components/story/StoryAudio.svelte";
  import StoryPlayer from "../lib/components/story/StoryPlayer.svelte";
  import { router } from "../lib/router.svelte";
  import { session } from "../lib/session.svelte";
  import { buildSlides, durationsOf } from "../lib/story/slides";
  import { markWrappedSeen } from "../lib/wrappedSeen";

  let data = $state<Wrapped | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    getWrapped().then(
      (w) => (data = w),
      (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
    );
  });

  const slides = $derived(data ? buildSlides(data) : []);

  // Leaving a story that had slides counts as watching it.
  $effect(() => {
    const user = session.user;
    const year = data?.year;
    if (!user || year === undefined || slides.length === 0) return;
    return () => markWrappedSeen(localStorage, user.id, year);
  });
  let paused = $state(false);
  const topTrack = $derived(data?.tracks[0]?.id);
  const close = (): void => router.back();
</script>

{#if error}
  <main><p class="error">{error}</p></main>
{:else if data && slides.length === 0}
  <main><p class="muted">Nothing played in {data.year} yet. Plays are counted from the day Skein started keeping history.</p></main>
{:else if data}
  <StoryPlayer durations={durationsOf(slides)} bind:paused onclose={close}>
    {#snippet extras()}
      {#if topTrack}<StoryAudio trackId={topTrack} {paused} />{/if}
    {/snippet}
    {#snippet slide(i)}
      {@const spec = slides[i]}
      {#if spec}{#key i}<SlideView {spec} />{/key}{/if}
    {/snippet}
  </StoryPlayer>
{/if}

<style>
  main {
    padding: 1.5rem 2rem;
  }
  .error {
    color: var(--error);
  }
</style>
