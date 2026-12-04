<script lang="ts">
  import { getSystemInfo } from "./lib/api/client";
  import ServerCard from "./lib/components/ServerCard.svelte";

  const info = getSystemInfo();
</script>

<header>
  <h1>Skein</h1>
</header>

<main>
  {#await info}
    <p class="muted">Connecting to server...</p>
  {:then server}
    <ServerCard {server} />
  {:catch err}
    <p class="error">{err instanceof Error ? err.message : String(err)}</p>
  {/await}
</main>

<style>
  header {
    padding: 1rem 2rem;
    border-bottom: 1px solid var(--line);
  }
  h1 {
    margin: 0;
    font-size: 1.5rem;
    letter-spacing: 0.05em;
  }
  main {
    padding: 2rem;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
