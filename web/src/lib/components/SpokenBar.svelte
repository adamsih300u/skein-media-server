<script lang="ts">
  import type { Snippet } from "svelte";
  import { clock } from "../format";
  import type { SpokenPlayer } from "../spoken";
  import Icon from "./Icon.svelte";

  // The bar along the bottom while a book or an episode is open. Like the
  // music bar it survives page changes, so listening carries on while you browse.
  interface Props {
    player: SpokenPlayer;
    label: string;
    title: string;
    href: string;
    /** The line under the title; the player's error or "Loading" replaces it. */
    line: string;
    art?: string | undefined;
    /** Shows previous/next buttons, for chapters. */
    onstep?: ((direction: 1 | -1) => void) | undefined;
    /** More buttons, such as a bookmark. */
    extra?: Snippet;
  }
  const { player, label, title, href, line, art, onstep, extra }: Props = $props();

  const left = $derived(Math.max(player.duration - player.position, 0));
  const sleepLabel = $derived(player.sleep.minutes === 0 ? "Sleep" : `${Math.ceil(player.sleep.left / 60_000)} min`);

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
    <a {href}><strong>{title}</strong></a>
    <span>{player.error ?? (player.waiting ? "Loading…" : line)}</span>
  </div>
  <div class="transport">
    {#if onstep}<button class="icon" onclick={() => onstep(-1)} aria-label="Previous chapter"><Icon name="previous" /></button>{/if}
    <button class="icon" onclick={player.back} aria-label="Back 15 seconds" title="Back 15 seconds"><Icon name="replay" size={24} /></button>
    <button class="icon play" onclick={() => player.toggle()} aria-label={player.paused ? "Play" : "Pause"}><Icon name={player.paused ? "play" : "pause"} size={26} /></button>
    <button class="icon" onclick={player.forward} aria-label="Forward 30 seconds" title="Forward 30 seconds"><Icon name="forward" size={24} /></button>
    {#if onstep}<button class="icon" onclick={() => onstep(1)} aria-label="Next chapter"><Icon name="next" /></button>{/if}
  </div>
  <div class="seek">
    <span>{clock(player.position)}</span>
    <input type="range" min="0" max={player.duration || 1} step="1000" value={player.position} aria-label="Seek" onchange={(e) => player.seek(Number(e.currentTarget.value))} />
    <span>-{clock(left)}</span>
  </div>
  <div class="opts">
    <button class="icon txt" class:on={player.rate !== 1} onclick={() => player.cycleSpeed()} aria-label="Speed {player.rate}" title="Playback speed">{player.rate}×</button>
    {@render extra?.()}
    <button class="icon txt" class:on={player.sleep.minutes > 0} onclick={() => player.sleep.cycle()} aria-label="Sleep timer" title="Sleep timer">{sleepLabel}</button>
    <button class="icon" onclick={() => player.close()} aria-label="Close player">✕</button>
  </div>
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
  .meta a {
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
  }
  .transport,
  .opts,
  .seek {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .seek input {
    flex: 1;
  }
  .icon {
    background: none;
    padding: 0.25rem;
    display: inline-flex;
    color: inherit;
  }
  :global(.bar .icon.on) {
    color: var(--accent, #7aa2ff);
  }
  .txt {
    font-size: 0.85rem;
    white-space: nowrap;
  }
  @media (max-width: 52rem) {
    .bar {
      grid-template-columns: 3rem 1fr auto;
    }
    .seek,
    .opts .txt,
    .transport .icon:not(.play) {
      display: none;
    }
  }
</style>
