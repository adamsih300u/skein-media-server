<script lang="ts">
  import { ICONS, type IconName } from "../playback/icons";

  interface Props {
    name: IconName;
    size?: number;
  }
  const { name, size = 22 }: Props = $props();
  const shape = $derived<{ d: string; solid?: boolean }>(ICONS[name]);
</script>

<svg
  viewBox="0 0 24 24"
  width={size}
  height={size}
  fill={shape.solid ? "currentColor" : "none"}
  stroke={shape.solid ? "none" : "currentColor"}
  stroke-width={name === "more" ? 3 : 2}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <path d={shape.d} />
</svg>
