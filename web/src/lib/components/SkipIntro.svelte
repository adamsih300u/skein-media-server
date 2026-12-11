<script lang="ts">
  import type { Markers } from "../api/client";
  import type { PlayerController } from "../playback/controller.svelte";
  import { introAt } from "../playback/markers";

  interface Props {
    ctl: PlayerController;
    intro: Markers["intro"];
    /** The controls are showing; the button then sits above them. */
    awake: boolean;
  }
  const { ctl, intro, awake }: Props = $props();
  const span = $derived(introAt(intro, ctl.time));
</script>

{#if span}
  <button type="button" class="skip" class:raised={awake} onclick={() => ctl.seek(span.endSeconds)}>Skip intro</button>
{/if}

<style>
  .skip {
    position: absolute;
    z-index: 2; /* Above the gesture layer (1), level with the dock. */
    right: 1.5rem;
    bottom: 2rem;
    padding: 0.6rem 1.2rem;
    border: 1px solid #fff8;
    border-radius: 0.4rem;
    background: #000b;
    color: #fff;
    font: inherit;
    font-weight: 600;
    cursor: pointer;
    transition: bottom 0.2s;
  }
  .skip:hover,
  .skip:focus-visible {
    background: #fff;
    color: #000;
  }
  .skip.raised {
    bottom: var(--overlay-raised, 10.5rem);
  }
</style>
