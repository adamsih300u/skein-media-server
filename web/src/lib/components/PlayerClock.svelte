<script lang="ts">
  import { endsAt, timeOfDay } from "../endsAt";
  import { wallClock } from "../wallClock.svelte";

  // The time of day and when this will finish, for a player that hides the
  // device's own clock.
  interface Props {
    remainingMs: number;
  }
  const { remainingMs }: Props = $props();

  const time = $derived(timeOfDay(wallClock.now));
  const ends = $derived(endsAt(remainingMs, wallClock.now));
</script>

<div class="clock">
  <strong>{time}</strong>
  {#if ends}<span>Ends at {ends}</span>{/if}
</div>

<style>
  .clock {
    display: flex;
    flex: none;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.25rem;
    font-variant-numeric: tabular-nums;
    text-shadow: 0 1px 8px #000;
  }
  strong {
    font-size: 1.4rem;
  }
  span {
    color: #ffffffc0;
  }
</style>
