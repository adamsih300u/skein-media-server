<script lang="ts">
  import { untrack } from "svelte";
  import { music } from "../../music/engine.svelte";
  import { planSource } from "../../music/source";

  interface Props {
    /** The track that plays quietly under the story. */
    trackId: string;
    /** The story is paused, so the music is too. */
    paused: boolean;
  }
  const { trackId, paused }: Props = $props();

  const KEY = "skein.story.sound";
  const VOLUME = 0.3;
  const SKIP_INTO_TRACK_S = 30;

  let wanted = $state(localStorage.getItem(KEY) !== "off");
  let url = $state<string | null>(null);
  let converted = false;
  let el = $state<HTMLAudioElement>();

  // The story is a quiet moment: whatever was playing stops.
  $effect(() => {
    untrack(() => void music.toggle(false));
    planSource(trackId).then(
      (s) => {
        converted = s.converted;
        url = s.url;
      },
      () => (url = null),
    );
  });

  $effect(() => {
    if (!el) return;
    el.volume = VOLUME;
    if (wanted && !paused) el.play().catch(() => {});
    else el.pause();
  });

  // A file that can be range-seeked starts past the intro.
  function skipIntro(): void {
    if (el && !converted && el.duration > SKIP_INTO_TRACK_S * 3) el.currentTime = SKIP_INTO_TRACK_S;
  }

  function toggle(): void {
    wanted = !wanted;
    localStorage.setItem(KEY, wanted ? "on" : "off");
  }
</script>

{#if url}
  <audio bind:this={el} src={url} loop preload="auto" onloadedmetadata={skipIntro}></audio>
  <button class="sound" class:off={!wanted} onclick={toggle} aria-label={wanted ? "Turn the music off" : "Turn the music on"} aria-pressed={wanted}>♪</button>
{/if}

<style>
  .sound {
    position: absolute;
    top: 1.2rem;
    right: 5.6rem;
    z-index: 3;
    color: #fff;
    background: none;
    border: 0;
    font-size: 1.2rem;
    padding: 0.4rem 0.7rem;
    cursor: pointer;
  }
  .off {
    opacity: 0.45;
    text-decoration: line-through;
  }
</style>
