<script lang="ts">
  import type { Chapter, MediaStream } from "../api/client";
  import { clock } from "../format";
  import type { PlayerController } from "../playback/controller.svelte";
  import { trackLabel } from "../playback/tracks";
  import BarMenu, { type MenuItem } from "./BarMenu.svelte";
  import Icon from "./Icon.svelte";
  import PlayerButton from "./PlayerButton.svelte";
  import PlayerClock from "./PlayerClock.svelte";
  import PlayerTitle from "./PlayerTitle.svelte";
  import type { TrickplayFrames } from "../playback/trickplay";
  import Scrubber from "./Scrubber.svelte";
  import SeekButtons from "./SeekButtons.svelte";
  import VolumeSlider from "./VolumeSlider.svelte";

  // The one control bar for every player surface: it reads a PlayerController
  // and knows nothing about where the video is shown.
  interface Props {
    ctl: PlayerController;
    name: string;
    detail?: string | undefined;
    logo?: string | undefined;
    audio: MediaStream[];
    subtitles: MediaStream[];
    /** Stream index of the audio now playing. */
    audioIndex: number | undefined;
    /** Whether the language filter is on; undefined hides the switch. */
    languageFilter: boolean | undefined;
    /** Stream index of the subtitles now showing; null for off. */
    subIndex: number | null;
    stats: boolean;
    chapters: Chapter[];
    /** Preview frames for the scrub bar; null when the title has none. */
    frames?: TrickplayFrames | null;
    /** Shown while the viewer is active (or playback is paused). */
    awake: boolean;
    onaudio: (index: number) => void;
    onfilter: (on: boolean) => void;
    onsub: (index: number | null) => void;
    onstats: () => void;
    onclose: () => void;
  }
  const { ctl, name, detail, logo, audio, subtitles, audioIndex, languageFilter, subIndex, stats, chapters, frames = null, awake, onaudio, onfilter, onsub, onstats, onclose }: Props = $props();

  type Menu = "cc" | "audio" | "more";
  let open = $state<Menu | null>(null);
  const toggle = (m: Menu) => (): void => {
    open = open === m ? null : m;
  };
  const pick = (act: () => void) => (): void => {
    act();
    open = null;
  };

  const subItems = $derived<MenuItem[]>([
    { label: "Off", selected: subIndex === null, onpick: pick(() => onsub(null)) },
    ...subtitles.map((s) => ({ label: trackLabel(s), selected: subIndex === s.index, onpick: pick(() => onsub(s.index)) })),
  ]);
  const audioItems = $derived<MenuItem[]>([
    ...audio.map((a) => ({ label: trackLabel(a), selected: audioIndex === a.index, onpick: pick(() => onaudio(a.index)) })),
    ...(languageFilter === undefined ? [] : [{ label: "Language filter", selected: languageFilter, onpick: pick(() => onfilter(!languageFilter)) }]),
  ]);
  const moreItems = $derived<MenuItem[]>([{ label: `${stats ? "Hide" : "Show"} stats`, selected: stats, onpick: pick(onstats) }]);

  // Clicking anywhere outside a menu closes it.
  function away(e: PointerEvent): void {
    if (!(e.target instanceof Element) || !e.target.closest("[data-menu]")) open = null;
  }
</script>

<svelte:window onpointerdown={away} />

<button type="button" class="exit" class:awake aria-label="Close player" title="Close" onclick={onclose}>
  <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
    <path d="M15 5l-7 7 7 7" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</button>

<div class="dock" class:awake={awake || open !== null} role="toolbar" aria-label="Player controls">
  <div class="head">
    <PlayerTitle {name} {detail} {logo} />
    <PlayerClock remainingMs={(ctl.duration - ctl.time) * 1000} />
  </div>
  <Scrubber time={ctl.time} duration={ctl.duration} buffered={ctl.bufferedEnd} {chapters} {frames} onseek={(s) => ctl.seek(s)} />
  <div class="row">
    <div class="cluster">
      <PlayerButton label={ctl.paused ? "Play" : "Pause"} title={`${ctl.paused ? "Play" : "Pause"} (Space)`} icon={ctl.paused ? "play" : "pause"} size={26} onclick={() => ctl.toggle()} />
      <SeekButtons {ctl} {chapters} />
      <VolumeSlider level={ctl.volume} muted={ctl.muted} key="M" onlevel={(v) => ctl.setVolume(v)} onmute={() => ctl.toggleMute()} />
      <span class="time">{clock(ctl.time * 1000)} / {clock(ctl.duration * 1000)}</span>
    </div>
    <div class="cluster">
      <BarMenu label="Subtitles" items={subItems} open={open === "cc"} ontoggle={toggle("cc")}><Icon name="captions" /></BarMenu>
      <BarMenu label="Audio" items={audioItems} open={open === "audio"} ontoggle={toggle("audio")}><Icon name="audio" /></BarMenu>
      <BarMenu label="More" items={moreItems} open={open === "more"} ontoggle={toggle("more")}><Icon name="more" /></BarMenu>
      {#if ctl.pipAvailable}
        <PlayerButton label="Picture in picture" icon="pip" aria-pressed={ctl.pip} onclick={() => ctl.togglePip()} />
      {/if}
      {#if ctl.cast}
        <PlayerButton label={ctl.cast === "airplay" ? "AirPlay" : "Cast"} icon={ctl.cast} onclick={() => ctl.openCast()} />
      {/if}
      <PlayerButton label={ctl.fullscreen ? "Exit fullscreen" : "Fullscreen"} title="Fullscreen (F)" icon={ctl.fullscreen ? "exitFullscreen" : "fullscreen"} onclick={() => ctl.toggleFullscreen()} />
    </div>
  </div>
</div>

<style>
  .dock {
    position: absolute;
    inset: auto 0 0;
    z-index: 2;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.3rem;
    padding: 4rem 2rem 0.8rem;
    color: #fff;
    background: linear-gradient(transparent, #000c);
    opacity: 0;
    visibility: hidden;
    transition:
      opacity 0.2s,
      visibility 0s 0.2s;
  }
  .dock.awake,
  .exit.awake,
  .exit:focus-visible {
    opacity: 1;
    visibility: visible;
    transition-delay: 0s;
  }
  .head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 1rem;
  }
  .row {
    display: flex;
    flex-wrap: wrap; /* a phone gets two rows of buttons */
    align-items: center;
    justify-content: space-between;
    gap: 0 1rem;
  }
  .cluster {
    display: flex;
    align-items: center;
    gap: 0.1rem;
  }
  .time {
    margin-left: 0.6rem;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    text-shadow: 0 1px 6px #000;
  }
  /* Same size and place as the Back button on other pages. */
  .exit {
    position: absolute;
    top: 0.75rem;
    left: 2rem;
    z-index: 2;
    display: grid;
    place-items: center;
    width: 2.5rem;
    height: 2.5rem;
    padding: 0;
    border-radius: 50%;
    background: #14141cb8;
    backdrop-filter: blur(10px);
    opacity: 0;
    visibility: hidden;
    transition:
      opacity 0.2s,
      visibility 0s 0.2s;
  }
  @media (max-width: 40rem) {
    .dock {
      padding-inline: 0.8rem;
    }
    .time {
      display: none;
    }
  }
</style>
