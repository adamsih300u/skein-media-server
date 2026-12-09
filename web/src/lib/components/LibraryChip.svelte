<script lang="ts">
  import type { Library } from "../api/client";
  import { href } from "../router.svelte";

  interface Props {
    lib: Library;
  }
  const { lib }: Props = $props();
</script>

<!-- A chip is plain text on the theme's colors (ADR 0034). -->
<a class="chip" href={href(`/library/${lib.id}`)}>{lib.name}</a>

<style>
  .chip {
    padding: 0.45rem 1rem;
    border: 1px solid var(--line);
    border-radius: 999px;
    background: var(--panel);
    color: var(--text);
    text-decoration: none;
  }
  .chip:hover,
  .chip:focus-visible {
    border-color: var(--accent);
    outline: none;
  }
</style>
