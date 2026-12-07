<script lang="ts">
  // The position slider of the audio bars, with the time on each side. While
  // it is held it shows the held spot, so playback can't pull it back.
  interface Props {
    position: number;
    duration: number;
    step: number;
    /** The time on the left. */
    elapsed: (at: number) => string;
    /** The time on the right. */
    total: (at: number) => string;
    onseek: (to: number) => void;
  }
  const { position, duration, step, elapsed, total, onseek }: Props = $props();

  let held = $state<number | null>(null);
  const shown = $derived(held ?? position);

  // Letting go back where the drag began fires no "change", so the release
  // events commit too; whichever comes first wins.
  function commit(): void {
    if (held === null) return;
    const to = held;
    held = null;
    onseek(to);
  }
</script>

<div class="seek">
  <span>{elapsed(shown)}</span>
  <input
    type="range"
    min="0"
    max={duration || 1}
    {step}
    value={shown}
    aria-label="Seek"
    aria-valuetext={elapsed(shown)}
    oninput={(e) => (held = Number(e.currentTarget.value))}
    onchange={commit}
    onpointerup={commit}
    onpointercancel={commit}
    onblur={commit}
  />
  <span>{total(shown)}</span>
</div>

<style>
  .seek {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  input {
    flex: 1;
  }
  span {
    color: var(--muted);
    font-size: 0.8rem;
  }
  @media (max-width: 52rem) {
    .seek {
      display: none;
    }
  }
</style>
