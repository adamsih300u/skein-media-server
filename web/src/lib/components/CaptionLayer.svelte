<script lang="ts">
  import type { CaptionStyle } from "../api/client";
  import { captionLook, captionScale } from "../playback/captions";

  type Props = { text: string; look: CaptionStyle };
  const { text, look }: Props = $props();
</script>

<!-- Same box and units as the preview in CaptionEditor, so both agree. The last line stays on the position line, however many lines there are. -->
<div class="layer" aria-hidden="true">
  {#if text}
    <span class="cue" style={`bottom: ${look.position}%; font-size: ${5 * captionScale(look)}cqh; ${captionLook(look)}`}>{text}</span>
  {/if}
</div>

<style>
  .layer {
    position: absolute;
    inset: 0;
    container-type: size;
    pointer-events: none;
  }
  .cue {
    position: absolute;
    left: 50%;
    transform: translateX(-50%);
    max-width: 80%;
    padding: 0.1em 0.4em;
    text-align: center;
    white-space: pre-line;
    line-height: 1.25;
    font-family: sans-serif;
  }
</style>
