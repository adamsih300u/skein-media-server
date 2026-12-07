<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import type { IconName } from "../playback/icons";
  import Icon from "./Icon.svelte";

  // The one round button of every player, video and audio, so size, hover and
  // the "on" colour can't drift apart.
  interface Props extends HTMLButtonAttributes {
    /** Accessible name, and the tooltip unless `title` is given. */
    label: string;
    icon?: IconName;
    size?: number;
    /** Small number inside the icon, such as a skip length. */
    badge?: number;
    children?: Snippet;
  }
  const { label, icon, size = 22, badge, children, title, class: extra, ...rest }: Props = $props();
</script>

<button type="button" {...rest} class={["pb", extra]} aria-label={label} title={title ?? label}>
  {#if icon}<Icon name={icon} {size} />{/if}
  {#if badge !== undefined}<span class="badge">{badge}</span>{/if}
  {@render children?.()}
</button>

<style>
  .pb {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.3rem;
    min-width: 2.25rem;
    min-height: 2.25rem;
    padding: 0.35rem;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: inherit;
    white-space: nowrap;
  }
  .pb:hover,
  .pb[aria-expanded="true"] {
    background: #fff2;
  }
  .pb.on,
  .pb[aria-pressed="true"] {
    color: var(--accent);
  }
  /* The jump length sits inside the circular arrow. */
  .badge {
    position: absolute;
    font-size: 0.5rem;
    font-weight: 700;
    line-height: 1;
    pointer-events: none;
  }
</style>
