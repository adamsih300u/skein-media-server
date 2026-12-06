<script lang="ts">
  import type { Snippet } from "svelte";
  import { fill, next, prev, start, tick, type StoryState } from "../../story/clock";

  interface Props {
    durations: readonly number[];
    slide: Snippet<[number]>;
    /** Extra controls, drawn over the story. */
    extras?: Snippet;
    /** True while the story is held, paused or out of view. */
    paused?: boolean;
    onclose: () => void;
  }
  let { durations, slide, extras, paused = $bindable(false), onclose }: Props = $props();

  let clock = $state<StoryState>(start);
  let held = $state(false);
  let manual = $state(false);
  let hidden = $state(typeof document !== "undefined" && document.hidden);
  const stopped = $derived(held || manual || hidden);
  $effect(() => {
    paused = stopped;
  });

  $effect(() => {
    let last = performance.now();
    let raf = 0;
    const loop = (now: number): void => {
      const dt = Math.min(now - last, 250);
      last = now;
      if (!stopped) clock = tick(clock, dt, durations);
      raf = requestAnimationFrame(loop);
    };
    raf = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(raf);
  });

  const forward = (): void => {
    clock = next(clock, durations.length);
  };
  const back = (): void => {
    clock = prev(clock);
  };

  // A quick tap moves; a press held down pauses and lets go to carry on.
  let downAt = 0;
  const press = (): void => {
    downAt = performance.now();
    held = true;
  };
  const release = (go: () => void): void => {
    const long = performance.now() - downAt > 250;
    held = false;
    if (!long) go();
  };

  function onKey(e: KeyboardEvent): void {
    if (e.key === "ArrowRight") forward();
    else if (e.key === "ArrowLeft") back();
    else if (e.key === " ") manual = !manual;
    else if (e.key === "Escape") onclose();
    else return;
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={onKey} />
<svelte:document onvisibilitychange={() => (hidden = document.hidden)} />

<div class="story" role="dialog" aria-label="Your year, as a story">
  <div class="bars" aria-hidden="true">
    {#each durations as _, i (i)}
      <span class="bar"><i style:transform="scaleX({fill(clock, i, durations)})"></i></span>
    {/each}
  </div>
  <button class="close" onclick={onclose} aria-label="Close">×</button>
  <button class="pause" onclick={() => (manual = !manual)} aria-label={manual ? "Play" : "Pause"}>{manual ? "▶" : "❚❚"}</button>

  {@render extras?.()}

  <button class="zone left" tabindex="-1" aria-label="Previous" onpointerdown={press} onpointerup={() => release(back)} onpointerleave={() => (held = false)}></button>
  <button class="zone right" tabindex="-1" aria-label="Next" onpointerdown={press} onpointerup={() => release(forward)} onpointerleave={() => (held = false)}></button>

  <div class="content">
    {#key clock.index}{@render slide(clock.index)}{/key}
  </div>
</div>

<style>
  .story {
    position: fixed;
    inset: 0;
    z-index: 100;
    background: #000;
    color: #fff;
    overflow: hidden;
  }
  .bars {
    position: absolute;
    top: 0.7rem;
    left: 0.8rem;
    right: 0.8rem;
    z-index: 3;
    display: flex;
    gap: 0.3rem;
  }
  .bar {
    flex: 1;
    height: 0.2rem;
    border-radius: 1rem;
    background: rgb(255 255 255 / 0.3);
    overflow: hidden;
  }
  .bar i {
    display: block;
    height: 100%;
    background: #fff;
    transform-origin: left;
  }
  .close,
  .pause {
    position: absolute;
    top: 1.2rem;
    z-index: 3;
    color: #fff;
    background: none;
    border: 0;
    font-size: 1.1rem;
    padding: 0.4rem 0.7rem;
    cursor: pointer;
  }
  .close {
    right: 0.6rem;
    font-size: 1.8rem;
    line-height: 1;
  }
  .pause {
    right: 3.2rem;
  }
  .zone {
    position: absolute;
    top: 3.5rem;
    bottom: 0;
    z-index: 1;
    background: none;
    border: 0;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
  .left {
    left: 0;
    width: 30%;
  }
  .right {
    right: 0;
    width: 70%;
  }
  .content {
    position: absolute;
    inset: 0;
    z-index: 2;
    pointer-events: none;
  }
</style>
