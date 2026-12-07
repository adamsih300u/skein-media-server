<script lang="ts">
  import type { Chapter } from "../api/client";
  import type { PlayerController } from "../playback/controller.svelte";
  import { nextChapter, previousChapter, SKIP_SECONDS } from "../playback/seek";
  import PlayerButton from "./PlayerButton.svelte";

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
    <PlayerButton label="Previous chapter" title="Previous chapter ([)" icon="previous" size={20} onclick={() => goTo(previousChapter(chapters, ctl.time))} />
  {/if}
  <PlayerButton label={`Back ${SKIP_SECONDS} seconds`} title={`Back ${SKIP_SECONDS}s (J)`} icon="replay" badge={SKIP_SECONDS} onclick={() => ctl.skip(-SKIP_SECONDS)} />
  <PlayerButton label={`Forward ${SKIP_SECONDS} seconds`} title={`Forward ${SKIP_SECONDS}s (L)`} icon="forward" badge={SKIP_SECONDS} onclick={() => ctl.skip(SKIP_SECONDS)} />
  {#if chapters.length > 0}
    <PlayerButton label="Next chapter" title="Next chapter (])" icon="next" size={20} onclick={() => goTo(nextChapter(chapters, ctl.time))} />
  {/if}
</div>

<style>
  .seek {
    display: flex;
    align-items: center;
    gap: 0.1rem;
  }
</style>
