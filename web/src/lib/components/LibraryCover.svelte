<script lang="ts">
  import type { Library } from "../api/client";
  import { appearance } from "../appearance.svelte";
  import { posterUrl } from "../images";

  interface Props {
    lib: Library;
  }
  const { lib }: Props = $props();

  // The background is always a theme color, so the tile is themed whether it
  // shows posters or just the color.
  const color = $derived(appearance.tileColor(lib.id) ?? "var(--panel)");
  const posters = $derived(appearance.tiles === "posters" ? lib.posters : []);
  const mid = $derived((posters.length - 1) / 2);
  // Album and book covers are square; movie and show posters are tall.
  const square = $derived(lib.kind === "music" || lib.kind === "audiobooks");
</script>

<div class="cover" class:square style:--tile={color}>
  {#each posters as p, i (p.itemId)}
    <img
      src={posterUrl(p, 240)}
      alt=""
      loading="lazy"
      decoding="async"
      style:--turn="{(i - mid) * 5}deg"
      style:--lift="{Math.abs(i - mid) * 0.35}rem"
    />
  {/each}
</div>

<style>
  .cover {
    display: flex;
    align-items: center;
    justify-content: center;
    aspect-ratio: 16 / 9;
    padding-bottom: 1.6rem; /* room for the label */
    overflow: hidden;
    background: linear-gradient(135deg, var(--tile), color-mix(in srgb, var(--tile) 55%, black));
  }
  img {
    height: 68%;
    aspect-ratio: 2 / 3;
    object-fit: cover;
    margin-left: -1.6rem;
    border-radius: 0.2rem;
    background: var(--panel);
    box-shadow: 0 0.2rem 0.6rem rgb(0 0 0 / 0.5);
    transform: translateY(var(--lift)) rotate(var(--turn));
    transition: margin-left 0.2s, transform 0.2s;
  }
  .square img {
    height: auto;
    width: 46%;
    aspect-ratio: 1;
    margin-left: -2.2rem;
  }
  img:first-child {
    margin-left: 0;
  }
  :global(a:hover) .cover img,
  :global(a:focus-visible) .cover img {
    margin-left: -0.6rem;
  }
  :global(a:hover) .cover img:first-child,
  :global(a:focus-visible) .cover img:first-child {
    margin-left: 0;
  }
  @media (prefers-reduced-motion: reduce) {
    img {
      transition: none;
    }
  }
</style>
