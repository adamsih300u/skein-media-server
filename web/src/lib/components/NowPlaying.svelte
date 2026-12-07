<script lang="ts">
  import type { ActiveStream } from "../api/client";
  import { listNowPlaying } from "../api/nowPlayingEndpoints";
  import StreamCard from "./StreamCard.svelte";

  // Everything being played, by every user and app, refreshed while open.
  const REFRESH_MS = 5000;
  let streams = $state<ActiveStream[] | null>(null);
  let error = $state<string | null>(null);

  $effect(() => {
    const load = (): void => {
      listNowPlaying().then(
        (list) => {
          streams = list;
          error = null;
        },
        (e: unknown) => (error = e instanceof Error ? e.message : String(e)),
      );
    };
    load();
    const t = setInterval(load, REFRESH_MS);
    return () => clearInterval(t);
  });

  const converting = $derived(streams?.filter((s) => s.delivery?.mode === "transcode").length ?? 0);
</script>

{#if error}<p class="error">{error}</p>{/if}
{#if streams && streams.length === 0}
  <p class="muted">Nothing is playing right now.</p>
{:else if streams}
  <p class="muted">{streams.length} playing, {converting} converting</p>
  <ul>
    {#each streams as s, i (i)}<li><StreamCard stream={s} /></li>{/each}
  </ul>
{/if}

<style>
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 0.75rem;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
