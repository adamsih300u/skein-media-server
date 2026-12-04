<script lang="ts">
  import type { Chapter } from "../api/client";
  import type { PlayerController } from "../playback/controller.svelte";
  import { nextChapter, previousChapter, SKIP_SECONDS } from "../playback/seek";
  import Icon from "./Icon.svelte";

  interface Props {
    ctl: PlayerController;
    chapters: Chapter[];
  }
  const { ctl, chapters }: Props = $props();

  function goTo(t: number | null): void {
    if (t !== null) ctl.seek(t);
  }
</script>

<div class="seek">
  {#if chapters.length > 0}
    <button type="button" aria-label="Previous chapter" title="Previous chapter ([)" onclick={() => goTo(previousChapter(chapters, ctl.time))}>
      <Icon name="previous" size={20} />
    </button>
  {/if}
  <button type="button" aria-label={`Back ${SKIP_SECONDS} seconds`} title={`Back ${SKIP_SECONDS}s (J)`} onclick={() => ctl.skip(-SKIP_SECONDS)}>
    <Icon name="replay" /><span>{SKIP_SECONDS}</span>
  </button>
  <button type="button" aria-label={`Forward ${SKIP_SECONDS} seconds`} title={`Forward ${SKIP_SECONDS}s (L)`} onclick={() => ctl.skip(SKIP_SECONDS)}>
    <Icon name="forward" /><span>{SKIP_SECONDS}</span>
  </button>
  {#if chapters.length > 0}
    <button type="button" aria-label="Next chapter" title="Next chapter (])" onclick={() => goTo(nextChapter(chapters, ctl.time))}>
      <Icon name="next" size={20} />
    </button>
  {/if}
</div>

<style>
  .seek {
    display: flex;
    align-items: center;
    gap: 0.1rem;
  }
  button {
    position: relative;
    display: grid;
    place-items: center;
    padding: 0.4rem;
    border: 0;
    border-radius: 50%;
    background: transparent;
    color: #fff;
  }
  button:hover {
    background: #fff2;
  }
  /* The jump length sits inside the circular arrow. */
  span {
    position: absolute;
    font-size: 0.5rem;
    font-weight: 700;
    line-height: 1;
    pointer-events: none;
  }
</style>
