<script lang="ts">
  import type { CaptionStyle } from "../api/client";
  import { captionLook, captionScale } from "../playback/captions";

  type Props = { value: CaptionStyle; onchange: (next: CaptionStyle) => void };
  const { value, onchange }: Props = $props();

  const sizes: { label: string; value: CaptionStyle["size"] }[] = [
    { label: "Small", value: "small" },
    { label: "Medium", value: "medium" },
    { label: "Large", value: "large" },
    { label: "Extra large", value: "xlarge" },
  ];
  const backgrounds: { label: string; value: CaptionStyle["background"] }[] = [
    { label: "None", value: "none" },
    { label: "Shadow", value: "shadow" },
    { label: "Box", value: "box" },
  ];
  const colors: { label: string; value: CaptionStyle["color"] }[] = [
    { label: "White", value: "white" },
    { label: "Yellow", value: "yellow" },
  ];

  const set = <K extends keyof CaptionStyle>(key: K, v: CaptionStyle[K]): void => onchange({ ...value, [key]: v });
</script>

<div class="frame" aria-hidden="true">
  <span class="line" style={`bottom: ${value.position}%; font-size: ${5 * captionScale(value)}cqh; ${captionLook(value)}`}>
    The quick brown fox jumps over the lazy dog.
  </span>
</div>
<label>
  Position: {value.position}% above the bottom
  <input type="range" min="0" max="40" step="1" value={value.position} oninput={(e) => set("position", e.currentTarget.valueAsNumber)} />
</label>
<label>
  Size
  <select value={value.size} onchange={(e) => set("size", e.currentTarget.value as CaptionStyle["size"])}>
    {#each sizes as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
  </select>
</label>
<label>
  Background
  <select value={value.background} onchange={(e) => set("background", e.currentTarget.value as CaptionStyle["background"])}>
    {#each backgrounds as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
  </select>
</label>
<label>
  Color
  <select value={value.color} onchange={(e) => set("color", e.currentTarget.value as CaptionStyle["color"])}>
    {#each colors as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
  </select>
</label>

<style>
  .frame {
    position: relative;
    aspect-ratio: 16 / 9;
    container-type: size;
    background: linear-gradient(160deg, #2b3a4a, #0e1319);
    border: 1px solid var(--line);
    border-radius: 6px;
    overflow: hidden;
  }
  .line {
    position: absolute;
    left: 50%;
    transform: translateX(-50%);
    max-width: 90%;
    padding: 0.1em 0.4em;
    text-align: center;
    line-height: 1.25;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>
