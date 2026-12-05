<script lang="ts">
  import { router } from "../router.svelte";
</script>

<div class="bar">
  <button class="back" onclick={() => router.back()} aria-label="Back" title="Back">
    <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
      <path d="M15 5l-7 7 7 7" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
  </button>
</div>

<style>
  .bar {
    /* Pinned just under the header, so Back is in reach however far the page
       has scrolled. Only as wide as the button, so it never covers content. */
    position: sticky;
    top: 4rem;
    z-index: 5;
    width: fit-content;
    margin: 0 0 0 2rem;
    padding: 0.5rem 0 0;
  }
  .back {
    display: grid;
    place-items: center;
    width: 2.5rem;
    height: 2.5rem;
    padding: 0;
    border-radius: 50%;
    background: color-mix(in srgb, var(--panel) 80%, transparent);
    backdrop-filter: blur(6px);
  }
</style>
