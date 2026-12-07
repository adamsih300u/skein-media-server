<script lang="ts">
  import PlayerButton from "./PlayerButton.svelte";

  // The one volume control, with mute, for video and audio alike.
  interface Props {
    level: number;
    muted: boolean;
    onlevel: (level: number) => void;
    onmute: () => void;
    /** Keyboard shortcut for mute, shown in the tooltip. */
    key?: string;
  }
  const { level, muted, onlevel, onmute, key }: Props = $props();

  const shown = $derived(muted ? 0 : level);
  const label = $derived(shown === 0 ? "Unmute" : "Mute");
</script>

<div class="volume">
  <PlayerButton {label} title={key ? `${label} (${key})` : label} onclick={onmute}>
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M11 5 6 9H3v6h3l5 4z" fill="currentColor" />
      {#if shown === 0}
        <path d="m16 9 5 6m0-6-5 6" />
      {:else}
        <path d="M15.5 8.5a5 5 0 0 1 0 7" />
        {#if shown > 0.5}<path d="M18.5 5.5a9 9 0 0 1 0 13" />{/if}
      {/if}
    </svg>
  </PlayerButton>
  <input
    type="range"
    min="0"
    max="1"
    step="0.01"
    value={shown}
    style:--fill={`${shown * 100}%`}
    aria-label="Volume"
    aria-valuetext={`${Math.round(shown * 100)}%`}
    oninput={(e) => onlevel(Number(e.currentTarget.value))}
  />
</div>

<style>
  .volume {
    display: flex;
    align-items: center;
    gap: 0.2rem;
  }
  input {
    appearance: none;
    width: 7rem;
    height: 1.2rem;
    margin: 0 0.5rem 0 0;
    background: transparent;
    cursor: pointer;
  }
  /* Phones use the hardware buttons. */
  @media (max-width: 40rem) {
    input {
      display: none;
    }
  }
  input::-webkit-slider-runnable-track {
    height: 4px;
    border-radius: 2px;
    background: linear-gradient(to right, var(--accent) var(--fill), #fff4 var(--fill));
  }
  input::-moz-range-track {
    height: 4px;
    border-radius: 2px;
    background: #fff4;
  }
  input::-moz-range-progress {
    height: 4px;
    border-radius: 2px;
    background: var(--accent);
  }
  input::-webkit-slider-thumb {
    appearance: none;
    width: 14px;
    height: 14px;
    margin-top: -5px;
    border: 0;
    border-radius: 50%;
    background: #fff;
  }
  input::-moz-range-thumb {
    width: 14px;
    height: 14px;
    border: 0;
    border-radius: 50%;
    background: #fff;
  }
</style>
