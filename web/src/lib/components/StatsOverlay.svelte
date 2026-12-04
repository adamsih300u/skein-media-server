<script lang="ts">
  import type { PlaybackPlan } from "../api/client";
  import { readStats, type StatRow } from "../playback/stats";

  interface Props {
    plan: PlaybackPlan;
    video: HTMLVideoElement | undefined;
    /** Current network estimate in bit/s, 0 when unknown. */
    bandwidth: () => number;
  }
  const { plan, video, bandwidth }: Props = $props();

  let rows = $state<StatRow[]>([]);

  $effect(() => {
    const tick = (): void => {
      rows = readStats(video, plan, bandwidth());
    };
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  });
</script>

<dl class="stats" aria-label="Playback statistics">
  {#each rows as [label, value] (label)}
    <dt>{label}</dt>
    <dd>{value}</dd>
  {/each}
</dl>

<style>
  .stats {
    position: absolute;
    left: 1rem;
    top: 3.5rem;
    z-index: 1;
    display: grid;
    grid-template-columns: auto auto;
    gap: 0.15rem 0.9rem;
    margin: 0;
    padding: 0.6rem 0.8rem;
    max-width: min(34rem, 90vw);
    font: 0.78rem/1.35 ui-monospace, monospace;
    background: #000b;
    color: #fff;
    pointer-events: none;
  }
  dt {
    color: var(--muted);
  }
  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
</style>
