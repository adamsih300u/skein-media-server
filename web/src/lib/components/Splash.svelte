<script lang="ts">
  import { onMount } from "svelte";
  import SkeinMark from "./SkeinMark.svelte";

  // Full-screen opening animation. It fades itself out, or on a click or key.
  interface Props {
    ondone: () => void;
  }
  const { ondone }: Props = $props();

  const SHOW_MS = 2200;
  const FADE_MS = 450;
  let leaving = $state(false);

  function leave(): void {
    if (leaving) return;
    leaving = true;
    setTimeout(ondone, FADE_MS);
  }

  onMount(() => {
    const t = setTimeout(leave, SHOW_MS);
    return () => clearTimeout(t);
  });
</script>

<svelte:window onkeydown={leave} />

<div class="splash" class:leaving style:--fade="{FADE_MS}ms" onclick={leave} role="presentation">
  <SkeinMark size={240} animate />
</div>

<style>
  .splash {
    position: fixed;
    inset: 0;
    z-index: 1000;
    display: grid;
    place-items: center;
    background: var(--bg);
    transition: opacity var(--fade) ease;
  }
  .leaving {
    opacity: 0;
    pointer-events: none;
  }
</style>
