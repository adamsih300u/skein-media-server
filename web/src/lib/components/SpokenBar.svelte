<script lang="ts">
  import type { Snippet } from "svelte";
  import type { Chapter } from "../api/client";
  import { endsAt } from "../endsAt";
  import { loudness } from "../playback/loudness.svelte";
  import { SKIP_BACK_MS, SKIP_FORWARD_MS, type SpokenPlayer } from "../spoken";
  import { wallClock } from "../wallClock.svelte";
  import AudioBar from "./AudioBar.svelte";
  import PlayerButton from "./PlayerButton.svelte";
  import VolumeSlider from "./VolumeSlider.svelte";

  // The buttons of a book or an episode, in the shared audio bar.
  interface Props {
    player: SpokenPlayer;
    label: string;
    title: string;
    href: string;
    /** The line under the title; the player's error or "Loading" replaces it. */
    line: string;
    art?: string | undefined;
    /** Marked on the position bar. */
    chapters?: readonly Chapter[];
    /** Shows previous/next buttons, for chapters. */
    onstep?: ((direction: 1 | -1) => void) | undefined;
    /** More buttons, such as a bookmark. */
    extra?: Snippet;
  }
  const { player, label, title, href, line, art, chapters = [], onstep, extra }: Props = $props();

  const back = SKIP_BACK_MS / 1000;
  const ahead = SKIP_FORWARD_MS / 1000;
  const sleepLabel = $derived(player.sleep.minutes === 0 ? "Sleep" : `${Math.ceil(player.sleep.left / 60_000)} min`);
  const stopsAt = $derived(player.sleep.minutes === 0 ? "" : endsAt(player.sleep.left, wallClock.now));
</script>

<AudioBar
  {label}
  {title}
  {href}
  {art}
  line={player.error ?? (player.waiting ? "Loading…" : line)}
  time={player.position / 1000}
  duration={player.duration / 1000}
  {chapters}
  remaining
  onseek={(s) => player.seek(s * 1000)}
>
  {#snippet transport()}
    {#if onstep}<PlayerButton class="wide" label="Previous chapter" icon="previous" size={20} onclick={() => onstep(-1)} />{/if}
    <PlayerButton class="wide" label={`Back ${back} seconds`} icon="replay" badge={back} onclick={() => player.back()} />
    <PlayerButton label={player.paused ? "Play" : "Pause"} icon={player.paused ? "play" : "pause"} size={26} onclick={() => player.toggle()} />
    <PlayerButton class="wide" label={`Forward ${ahead} seconds`} icon="forward" badge={ahead} onclick={() => player.forward()} />
    {#if onstep}<PlayerButton class="wide" label="Next chapter" icon="next" size={20} onclick={() => onstep(1)} />{/if}
  {/snippet}
  {#snippet options()}
    <PlayerButton class={["wide", { on: player.rate !== 1 }]} label={`Speed ${player.rate}`} title="Playback speed" onclick={() => player.cycleSpeed()}>
      <small>{player.rate}×</small>
    </PlayerButton>
    {@render extra?.()}
    <PlayerButton class={["wide", { on: player.sleep.minutes > 0 }]} label="Sleep timer" onclick={() => player.sleep.cycle()}>
      <small class="sleep">{sleepLabel}{#if stopsAt}<span>Stops at {stopsAt}</span>{/if}</small>
    </PlayerButton>
    <div class="wide">
      <VolumeSlider level={loudness.level} muted={loudness.muted} onlevel={loudness.set} onmute={loudness.toggleMute} />
    </div>
    <PlayerButton label="Close player" onclick={() => player.close()}>✕</PlayerButton>
  {/snippet}
</AudioBar>

<style>
  .sleep {
    display: grid;
    line-height: 1.15;
  }
  .sleep span {
    font-size: 0.65rem;
    opacity: 0.8;
  }
</style>
