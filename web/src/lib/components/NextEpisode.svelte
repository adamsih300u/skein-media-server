<script lang="ts">
  import type { Item, Markers } from "../api/client";
  import { episodeCode } from "../format";
  import type { PlayerController } from "../playback/controller.svelte";
  import { inCredits } from "../playback/markers";

  interface Props {
    ctl: PlayerController;
    credits: Markers["credits"];
    /** The episode that plays next; undefined after the last one. */
    next: Item | undefined;
    /** The controls are showing; the button then sits above them. */
    awake: boolean;
    onnext: (item: Item) => void;
  }
  const { ctl, credits, next, awake, onnext }: Props = $props();
  const shown = $derived(next !== undefined && inCredits(credits, ctl.time));
</script>

{#if shown && next}
  <button type="button" class="next" class:raised={awake} onclick={() => onnext(next)}>
    <small>Next episode · {episodeCode(next)}</small>
    <strong>{next.name}</strong>
  </button>
{/if}

<style>
  .next {
    position: absolute;
    z-index: 2; /* Above the gesture layer (1), level with the dock. */
    right: 1.5rem;
    bottom: 2rem;
    display: grid;
    gap: 0.15rem;
    max-width: 22rem;
    padding: 0.6rem 1.2rem;
    border: 1px solid #fff8;
    border-radius: 0.4rem;
    background: #000b;
    color: #fff;
    font: inherit;
    text-align: left;
    cursor: pointer;
    transition: bottom 0.2s;
  }
  .next small {
    opacity: 0.8;
  }
  .next strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .next:hover,
  .next:focus-visible {
    background: #fff;
    color: #000;
  }
  .next.raised {
    bottom: var(--overlay-raised, 10.5rem);
  }
</style>
