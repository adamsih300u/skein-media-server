<script lang="ts">
  import LinkDevice from "../lib/components/LinkDevice.svelte";

  let { code }: { code: string } = $props();
</script>

<main>
  <h1>Sign in a TV</h1>
  <LinkDevice {code} />
</main>

<style>
  main {
    padding: 1.5rem 2rem;
    max-width: 34rem;
  }
</style>
