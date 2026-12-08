<script lang="ts">
  import { href } from "../../router.svelte";
  import Icon from "../Icon.svelte";
  import TileLink from "../TileLink.svelte";

  // Live TV on Home, beside the libraries it is granted like.
  interface Props {
    channels: number;
  }
  const { channels }: Props = $props();
</script>

<TileLink href={href("/live")}>
  {#snippet cover()}<div class="cover"><Icon name="tv" size={64} /></div>{/snippet}
  <strong>Live TV</strong>
  <span>{channels} {channels === 1 ? "channel" : "channels"}</span>
</TileLink>

<style>
  .cover {
    display: flex;
    align-items: center;
    justify-content: center;
    aspect-ratio: 16 / 9;
    padding-bottom: 1.6rem; /* room for the label */
    background: linear-gradient(135deg, var(--panel), color-mix(in srgb, var(--panel) 55%, black));
  }
</style>
