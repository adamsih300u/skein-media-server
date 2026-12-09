<script lang="ts">
  import type { Library } from "../api/client";
  import { libraryImageUrl } from "../images";

  interface Props {
    lib: Library;
  }
  const { lib }: Props = $props();
</script>

<!-- The server draws the tile (ADR 0033); this only shows it. -->
<img class="cover" src={libraryImageUrl(lib, 480)} srcset="{libraryImageUrl(lib, 480)} 480w, {libraryImageUrl(lib, 960)} 960w" sizes="16rem" alt="" loading="lazy" decoding="async" />

<style>
  .cover {
    display: block;
    width: 100%;
    aspect-ratio: 16 / 9;
    object-fit: cover;
    background: var(--panel);
  }
</style>
