<script lang="ts">
  import { imageUrl } from "../images";
  import { music } from "../music/engine.svelte";
  import { clock } from "../music/entries";
  import { gainLabels, nextGainMode } from "../music/replaygain";
  import Icon from "./Icon.svelte";
  import QueuePanel from "./QueuePanel.svelte";

  // The bar along the bottom while anything is queued. It survives page
  // changes, which is what lets an album keep playing while you browse.
  const entry = $derived(music.entry);
  const art = $derived(entry?.art ? imageUrl(entry.art, "primary", 96) : undefined);
  const live = $derived(entry?.kind === "station");

  let showQueue = $state(false);
  let height = $state(0);

  // Pages keep clear of the bar, and the queue panel sits on top of it.
  $effect(() => {
    const root = document.documentElement.style;
    if (entry) root.setProperty("--player-h", `${height}px`);
    else root.removeProperty("--player-h");
    return () => root.removeProperty("--player-h");
  });
  $effect(() => {
    if (!entry) showQueue = false;
  });
</script>

{#if entry}
  {#if showQueue}<QueuePanel onclose={() => (showQueue = false)} />{/if}
  <div class="bar" role="region" aria-label="Music player" bind:clientHeight={height}>
    {#if art}<img src={art} alt="" />{:else}<div class="img"></div>{/if}
    <div class="meta">
      <strong>{entry.title}</strong>
      <span>{music.error ?? (music.waiting ? "Loading…" : music.line)}</span>
    </div>
    <div class="transport">
      <button class="icon" class:on={music.shuffle} onclick={() => music.toggleShuffle()} aria-label="Shuffle" aria-pressed={music.shuffle}><Icon name="shuffle" size={18} /></button>
      <button class="icon" onclick={() => music.prev()} aria-label="Previous"><Icon name="previous" /></button>
      <button class="icon play" onclick={() => music.toggle()} aria-label={music.paused ? "Play" : "Pause"}><Icon name={music.paused ? "play" : "pause"} size={26} /></button>
      <button class="icon" onclick={() => music.next()} aria-label="Next"><Icon name="next" /></button>
      <button class="icon" class:on={music.repeat !== "off"} onclick={() => music.cycleRepeat()} aria-label="Repeat {music.repeat}"><Icon name="repeat" size={18} />{#if music.repeat === "one"}<sup>1</sup>{/if}</button>
    </div>
    <div class="seek">
      <span>{clock(music.time)}</span>
      {#if live}
        <span class="liveTag">LIVE</span>
      {:else}
        <input type="range" min="0" max={music.duration || 1} step="1" value={music.time} aria-label="Seek" onchange={(e) => music.seek(Number(e.currentTarget.value))} />
        <span>{clock(music.duration)}</span>
      {/if}
    </div>
    <div class="opts">
      <button
        class="icon txt level"
        class:on={music.gainMode !== "off"}
        onclick={() => music.setGainMode(nextGainMode(music.gainMode))}
        title="{gainLabels[music.gainMode]} (ReplayGain). Click to change."
        aria-label={gainLabels[music.gainMode]}
      >
        <Icon name="audio" size={16} />{music.gainMode === "off" ? "Off" : music.gainMode === "track" ? "Track" : "Album"}
      </button>
      <input type="range" min="0" max="1" step="0.01" value={music.volume} aria-label="Volume" oninput={(e) => music.setVolume(Number(e.currentTarget.value))} />
      <button class="icon txt" class:on={showQueue} onclick={() => (showQueue = !showQueue)} aria-label="Queue" aria-pressed={showQueue}>☰ {music.queue.length}</button>
      <button class="icon" onclick={() => music.clear()} aria-label="Close player">✕</button>
    </div>
  </div>
{/if}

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
  .txt {
    font-size: 0.85rem;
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
  .icon.on {
    color: var(--accent, #7aa2ff);
  }
  .liveTag {
    flex: 1;
    color: var(--error);
  }
  .level {
    gap: 0.3rem;
    align-items: center;
    white-space: nowrap;
  }
  @media (max-width: 52rem) {
    .bar {
      grid-template-columns: 3rem 1fr auto;
    }
    .seek,
    .opts .level,
    .opts input,
    .transport .icon:not(.play) {
      display: none;
    }
    .transport .icon:nth-child(2),
    .transport .icon:nth-child(4) {
      display: inline-flex;
    }
  }
</style>
