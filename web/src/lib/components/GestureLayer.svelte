<script lang="ts">
  import type { PlayerController } from "../playback/controller.svelte";
  import { SKIP_SECONDS } from "../playback/seek";

  // The surface over the picture. Mouse: click plays or pauses, double-click
  // goes fullscreen. Touch: tap shows or hides the controls; double-tap the
  // left or right third skips, the middle plays or pauses.
  interface Props {
    ctl: PlayerController;
    /** A single touch tap. */
    ontap: () => void;
    /** Any interaction, to keep the controls up. */
    onwake: () => void;
  }
  const { ctl, ontap, onwake }: Props = $props();

  const DOUBLE_TAP_MS = 300;
  let layer = $state<HTMLDivElement>();
  let lastTap = 0;
  let tapTimer: ReturnType<typeof setTimeout> | undefined;

  function touch(e: PointerEvent): void {
    const r = layer?.getBoundingClientRect();
    if (!r) return;
    const x = (e.clientX - r.left) / r.width;
    if (e.timeStamp - lastTap < DOUBLE_TAP_MS) {
      clearTimeout(tapTimer);
      lastTap = 0;
      if (x < 1 / 3) ctl.skip(-SKIP_SECONDS);
      else if (x > 2 / 3) ctl.skip(SKIP_SECONDS);
      else ctl.toggle();
      onwake();
    } else {
      lastTap = e.timeStamp;
      tapTimer = setTimeout(ontap, DOUBLE_TAP_MS);
    }
  }

  const mouse = (e: PointerEvent | MouseEvent): boolean => !("pointerType" in e) || e.pointerType === "mouse";
</script>

<!-- Keyboard users have the global key map and the buttons in the bar. -->
<!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
<div
  class="layer"
  bind:this={layer}
  onpointerup={(e) => !mouse(e) && touch(e)}
  onclick={(e) => mouse(e) && ctl.toggle()}
  ondblclick={() => ctl.toggleFullscreen()}
></div>

<style>
  .layer {
    position: absolute;
    inset: 0;
    z-index: 1;
    touch-action: manipulation;
  }
</style>
