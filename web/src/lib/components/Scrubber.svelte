<script lang="ts">
  import type { Chapter } from "../api/client";
  import { clock } from "../format";
  import type { TrickplayFrames } from "../playback/trickplay";
  import { framePlace } from "../playback/trickplay";

  // The one position bar, for video, music, books and podcasts. While it is
  // held it shows the held spot, so playback can't pull it back.
  interface Props {
    /** Seconds. */
    time: number;
    duration: number;
    /** End of the buffered range, in seconds. */
    buffered?: number;
    chapters?: readonly Chapter[];
    onseek: (seconds: number) => void;
    /** The spot being dragged to, or null once let go. */
    ondrag?: (seconds: number | null) => void;
    /** Preview frames for the title; the tip shows the frame under the pointer. */
    frames?: TrickplayFrames | null;
  }
  const { time, duration, buffered = 0, chapters = [], onseek, ondrag, frames = null }: Props = $props();

  const KEY_SECONDS = 5;
  const BIG_KEY_SECONDS = 30;

  let track = $state<HTMLDivElement>();
  let hover = $state<number | null>(null); // fraction under the pointer
  let drag = $state<number | null>(null); // fraction being dragged to

  const frac = $derived(drag ?? (duration > 0 ? Math.min(time / duration, 1) : 0));
  const loaded = $derived(duration > 0 ? buffered / duration : 0);
  const marks = $derived(duration > 0 ? chapters.map((c) => c.startMs / 1000 / duration).filter((f) => f > 0 && f < 1) : []);
  $effect(() => ondrag?.(drag === null ? null : drag * duration));

  const at = (e: PointerEvent): number => {
    const r = track?.getBoundingClientRect();
    return r && r.width > 0 ? Math.min(Math.max((e.clientX - r.left) / r.width, 0), 1) : 0;
  };
  const ms = (f: number): number => f * duration * 1000;
  const chapterAt = (f: number): string => chapters.filter((c) => c.startMs <= ms(f)).at(-1)?.title ?? "";

  function down(e: PointerEvent): void {
    if (duration <= 0) return;
    track?.setPointerCapture(e.pointerId);
    drag = hover = at(e);
  }
  function move(e: PointerEvent): void {
    hover = at(e);
    if (drag !== null) drag = hover;
  }
  function up(): void {
    if (drag !== null) onseek(drag * duration);
    drag = null;
  }

  function key(e: KeyboardEvent): void {
    const step = e.shiftKey ? BIG_KEY_SECONDS : KEY_SECONDS;
    const to: Record<string, number> = {
      ArrowLeft: Math.max(time - step, 0),
      ArrowRight: Math.min(time + step, duration),
      Home: 0,
      End: duration,
    };
    const t = to[e.key];
    if (t === undefined) return;
    e.preventDefault();
    onseek(t);
  }

  const shown = $derived(hover ?? frac);
  const place = $derived(frames ? framePlace(frames.layout, ms(shown)) : undefined);
  const sheet = $derived(frames && place ? frames.sheetUrl(place.sheet) : undefined);
</script>

<!-- A slider: pointer to drag, arrows / Home / End from the keyboard. -->
<div
  class="scrub"
  class:active={hover !== null || drag !== null}
  role="slider"
  tabindex="0"
  aria-label="Seek"
  aria-valuemin={0}
  aria-valuemax={Math.round(duration)}
  aria-valuenow={Math.round(frac * duration)}
  aria-valuetext={`${clock(ms(frac))} of ${clock(duration * 1000)}`}
  bind:this={track}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onpointerleave={() => drag === null && (hover = null)}
  onkeydown={key}
>
  <div class="rail">
    <div class="buffered" style:width={`${loaded * 100}%`}></div>
    <div class="played" style:width={`${frac * 100}%`}></div>
    {#each marks as m (m)}<i style:left={`${m * 100}%`}></i>{/each}
  </div>
  <div class="thumb" style:left={`${frac * 100}%`}></div>
  {#if hover !== null}
    <div class="tip" style:--x={`${shown * 100}%`} style:--half={`${frames ? frames.layout.width / 2 + 8 : 48}px`}>
      {#if frames && place && sheet}
        {#await sheet then url}
          <div
            class="frame"
            style:width={`${frames.layout.width}px`}
            style:height={`${frames.layout.height}px`}
            style:background-image={`url(${url})`}
            style:background-position={`-${place.x}px -${place.y}px`}
          ></div>
        {/await}
      {/if}
      {#if chapterAt(shown)}<small>{chapterAt(shown)}</small>{/if}
      <span>{clock(ms(shown))}</span>
    </div>
  {/if}
</div>

<style>
  .scrub {
    position: relative;
    width: 100%;
    height: 1.4rem;
    display: flex;
    align-items: center;
    cursor: pointer;
    touch-action: none;
    outline: none;
  }
  .rail {
    position: relative;
    width: 100%;
    height: 4px;
    border-radius: 2px;
    background: #fff3;
    transition: height 0.12s;
  }
  .active .rail,
  .scrub:focus-visible .rail {
    height: 6px;
  }
  .buffered,
  .played {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: inherit;
  }
  .buffered {
    background: #fff5;
  }
  .played {
    background: var(--accent);
  }
  /* A thin gap in the rail at each chapter start. */
  i {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 2px;
    background: #0009;
  }
  .thumb {
    position: absolute;
    width: 14px;
    height: 14px;
    margin-left: -7px;
    border-radius: 50%;
    background: #fff;
    transform: scale(0);
    transition: transform 0.12s;
    pointer-events: none;
  }
  .active .thumb,
  .scrub:focus-visible .thumb {
    transform: scale(1);
  }
  .tip {
    position: absolute;
    bottom: 1.6rem;
    left: clamp(var(--half, 3rem), var(--x), calc(100% - var(--half, 3rem)));
    display: grid;
    gap: 0.1rem;
    padding: 0.25rem 0.6rem;
    border-radius: 0.5rem;
    background: #14141cee;
    text-align: center;
    transform: translateX(-50%);
    white-space: nowrap;
    pointer-events: none;
  }
  .frame {
    border-radius: 0.3rem;
    background-repeat: no-repeat;
    justify-self: center;
  }
  .tip small {
    color: var(--muted);
  }
  .tip span {
    font-variant-numeric: tabular-nums;
  }
</style>
