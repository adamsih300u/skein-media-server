<script lang="ts">
  import type { Snippet } from "svelte";
  import type { Chapter } from "../api/client";
  import { clock } from "../format";
  import Scrubber from "./Scrubber.svelte";

  // The frame of every audio player along the bottom: music, audiobooks and
  // podcasts. Each passes its own buttons; the layout is here once. It survives
  // page changes, so listening carries on while you browse.
  interface Props {
    label: string;
    title: string;
    href?: string | undefined;
    line: string;
    art?: string | undefined;
    /** Seconds. */
    time: number;
    duration: number;
    chapters?: readonly Chapter[];
    /** A radio station: no position to move. */
    live?: boolean;
    /** Show time left, not the length, on the right. */
    remaining?: boolean;
    onseek: (seconds: number) => void;
    /** Buttons; those with class "wide" are left out on narrow screens. */
    transport: Snippet;
    options: Snippet;
  }
  const { label, title, href, line, art, time, duration, chapters = [], live = false, remaining = false, onseek, transport, options }: Props = $props();

  let held = $state<number | null>(null);
  const shown = $derived(held ?? time);
  const right = $derived(remaining ? `-${clock(Math.max(duration - shown, 0) * 1000)}` : clock(duration * 1000));

  // Pages keep clear of the bar, and the queue panel sits on top of it.
  let height = $state(0);
  $effect(() => {
    const root = document.documentElement.style;
    root.setProperty("--player-h", `${height}px`);
    return () => root.removeProperty("--player-h");
  });
</script>

<div class="bar" role="region" aria-label={label} bind:clientHeight={height}>
  {#if art}<img src={art} alt="" />{:else}<div class="img"></div>{/if}
  <div class="meta">
    {#if href}<a {href}><strong>{title}</strong></a>{:else}<strong>{title}</strong>{/if}
    <span>{line}</span>
  </div>
  <div class="group transport">{@render transport()}</div>
  <div class="seek">
    <span>{clock(shown * 1000)}</span>
    {#if live}
      <span class="live">LIVE</span>
    {:else}
      <div class="track"><Scrubber {time} {duration} {chapters} {onseek} ondrag={(s) => (held = s)} /></div>
      <span>{right}</span>
    {/if}
  </div>
  <div class="group options">{@render options()}</div>
</div>

<style>
  .bar {
    position: fixed;
    inset: auto 0 0 0;
    z-index: 30;
    display: grid;
    grid-template-columns: 3rem minmax(8rem, 1fr) auto minmax(8rem, 2fr) auto;
    align-items: center;
    gap: 1rem;
    padding: 0.5rem 1rem;
    background: color-mix(in srgb, var(--panel) 94%, transparent);
    backdrop-filter: blur(10px);
    border-top: 1px solid #ffffff14;
  }
  img,
  .img {
    width: 3rem;
    height: 3rem;
    border-radius: 0.3rem;
    object-fit: cover;
    background: var(--bg);
  }
  .meta {
    display: grid;
    min-width: 0;
  }
  a {
    color: inherit;
    text-decoration: none;
  }
  .meta strong,
  .meta span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta span,
  .seek span {
    color: var(--muted);
    font-size: 0.8rem;
    font-variant-numeric: tabular-nums;
  }
  .group {
    display: flex;
    align-items: center;
    gap: 0.1rem;
  }
  .seek {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .track {
    flex: 1;
  }
  .seek .live {
    flex: 1;
    color: var(--error);
  }
  /* A mid-width window keeps mute but gives the volume's room to the position bar. */
  @media (max-width: 72rem) {
    .group :global(.volume input) {
      display: none;
    }
  }
  @media (max-width: 52rem) {
    .bar {
      grid-template-columns: 3rem 1fr auto auto;
      gap: 0.5rem;
    }
    .seek,
    .group :global(.wide) {
      display: none;
    }
  }
</style>
