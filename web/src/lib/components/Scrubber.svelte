<script lang="ts">
  import type { Chapter } from "../api/client";
  import { clock } from "../format";
  import type { PlayerController } from "../playback/controller.svelte";

  interface Props {
    ctl: PlayerController;
    chapters: Chapter[];
  }
  const { ctl, chapters }: Props = $props();

  const KEY_SECONDS = 5;
  const BIG_KEY_SECONDS = 30;

  let track = $state<HTMLDivElement>();
  let hover = $state<number | null>(null); // fraction under the pointer
  let drag = $state<number | null>(null); // fraction being dragged to

  const frac = $derived(drag ?? (ctl.duration > 0 ? ctl.time / ctl.duration : 0));
  const buffered = $derived(ctl.duration > 0 ? ctl.bufferedEnd / ctl.duration : 0);
  const marks = $derived(ctl.duration > 0 ? chapters.map((c) => c.startMs / 1000 / ctl.duration).filter((f) => f > 0 && f < 1) : []);

  const at = (e: PointerEvent): number => {
    const r = track?.getBoundingClientRect();
    return r && r.width > 0 ? Math.min(Math.max((e.clientX - r.left) / r.width, 0), 1) : 0;
  };
  const ms = (f: number): number => f * ctl.duration * 1000;
  const chapterAt = (f: number): string => chapters.filter((c) => c.startMs <= ms(f)).at(-1)?.title ?? "";

  function down(e: PointerEvent): void {
    if (ctl.duration <= 0) return;
    track?.setPointerCapture(e.pointerId);
    drag = hover = at(e);
  }
  function move(e: PointerEvent): void {
    hover = at(e);
    if (drag !== null) drag = hover;
  }
  function up(): void {
    if (drag !== null) ctl.seek(drag * ctl.duration);
    drag = null;
  }

  function key(e: KeyboardEvent): void {
    const step = e.shiftKey ? BIG_KEY_SECONDS : KEY_SECONDS;
    const to: Record<string, number> = {
      ArrowLeft: ctl.time - step,
      ArrowRight: ctl.time + step,
      Home: 0,
      End: ctl.duration,
    };
    const t = to[e.key];
    if (t === undefined) return;
    e.preventDefault();
    ctl.seek(t);
  }

  const shown = $derived(hover ?? frac);
</script>

<!-- A slider: pointer to drag, arrows / Home / End from the keyboard. -->
<div
  class="scrub"
  class:active={hover !== null || drag !== null}
  role="slider"
  tabindex="0"
  aria-label="Seek"
  aria-valuemin={0}
  aria-valuemax={Math.round(ctl.duration)}
  aria-valuenow={Math.round(frac * ctl.duration)}
  aria-valuetext={`${clock(ms(frac))} of ${clock(ctl.duration * 1000)}`}
  bind:this={track}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onpointerleave={() => drag === null && (hover = null)}
  onkeydown={key}
>
  <div class="rail">
    <div class="buffered" style:width={`${buffered * 100}%`}></div>
    <div class="played" style:width={`${frac * 100}%`}></div>
    {#each marks as m (m)}<i style:left={`${m * 100}%`}></i>{/each}
  </div>
  <div class="thumb" style:left={`${frac * 100}%`}></div>
  {#if hover !== null}
    <div class="tip" style:--x={`${shown * 100}%`}>
      {#if chapterAt(shown)}<small>{chapterAt(shown)}</small>{/if}
      <span>{clock(ms(shown))}</span>
    </div>
  {/if}
</div>

<style>
  .scrub {
    position: relative;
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
    background: var(--accent, #6cf);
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
    left: clamp(3rem, var(--x), calc(100% - 3rem));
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
  .tip small {
    color: var(--muted);
  }
  .tip span {
    font-variant-numeric: tabular-nums;
  }
</style>
