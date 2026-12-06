<script lang="ts">
  import { getWrapped } from "../api/wrappedEndpoints";
  import { preferences } from "../preferences.svelte";
  import { href } from "../router.svelte";
  import { session } from "../session.svelte";
  import { isWrappedSeason, listened } from "../wrapped";
  import { hasSeenWrapped } from "../wrappedSeen";

  let minutes = $state<number | null>(null);
  const season = isWrappedSeason();
  const year = new Date().getFullYear();
  // Once watched, the header button is enough.
  const seen = session.user ? hasSeenWrapped(localStorage, session.user.id, year) : false;

  // Only worth showing once there is something to look back on.
  $effect(() => {
    if (!season || seen || !preferences.wrapped) return;
    getWrapped().then(
      (w) => (minutes = w.plays > 0 ? w.minutes : null),
      () => (minutes = null),
    );
  });
</script>

{#if season && !seen && preferences.wrapped && minutes !== null}
  <a class="banner" href={href("/wrapped")}>
    <strong>Your {year} Wrapped is ready</strong>
    <span>{listened(minutes)} of listening and watching. See your year.</span>
  </a>
{/if}

<style>
  .banner {
    display: grid;
    gap: 0.2rem;
    margin: 0 0 1.5rem;
    padding: 1rem 1.25rem;
    border-radius: 0.8rem;
    color: inherit;
    background: linear-gradient(120deg, color-mix(in srgb, var(--accent) 55%, transparent), color-mix(in srgb, var(--accent) 12%, transparent));
    border: 1px solid var(--line);
  }
  strong {
    font-size: 1.15rem;
  }
</style>
