<script lang="ts">
  import type { UserData } from "../api/client";
  import { setFavorite, setPlayed } from "../api/endpoints";

  // Watched and favorite toggles for the signed-in user only. `icons` shows
  // round icon buttons (titles and aria labels carry the words).
  interface Props {
    itemId: string;
    data: UserData | undefined;
    folder: boolean;
    icons?: boolean;
    /** False where watched means nothing, as for music and audiobooks. */
    watchable?: boolean;
  }
  const { itemId, data, folder, icons = false, watchable = true }: Props = $props();

  let current = $state<UserData | undefined>(undefined);
  let busy = $state(false);
  let error = $state<string | null>(null);
  const shown = $derived(current ?? data);
  const playedLabel = $derived(shown?.played ? "Watched" : folder ? "Mark all watched" : "Mark watched");
  const favoriteLabel = $derived(shown?.isFavorite ? "Favorite" : "Add to favorites");

  async function toggle(change: () => Promise<UserData>): Promise<void> {
    busy = true;
    error = null;
    try {
      current = await change();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="row" class:icons>
  {#if watchable}
  <button
    class:on={shown?.played}
    disabled={busy}
    aria-pressed={shown?.played ?? false}
    aria-label={playedLabel}
    title={playedLabel}
    onclick={() => toggle(() => setPlayed(itemId, !shown?.played))}
  >
    {#if icons}
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M5 13l4 4 10-10" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    {:else}{playedLabel}{/if}
  </button>
  {/if}
  <button
    class:on={shown?.isFavorite}
    disabled={busy}
    aria-pressed={shown?.isFavorite ?? false}
    aria-label={favoriteLabel}
    title={favoriteLabel}
    onclick={() => toggle(() => setFavorite(itemId, !shown?.isFavorite))}
  >
    {#if icons}
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path
          d="M12 20s-7-4.5-7-10a4 4 0 0 1 7-2.5A4 4 0 0 1 19 10c0 5.5-7 10-7 10z"
          fill={shown?.isFavorite ? "currentColor" : "none"}
          stroke="currentColor"
          stroke-width="2"
          stroke-linejoin="round"
        />
      </svg>
    {:else}{favoriteLabel}{/if}
  </button>
  {#if watchable && folder && shown?.unplayedCount}<span class="muted">{shown.unplayedCount} unwatched</span>{/if}
  {#if error}<span class="error">{error}</span>{/if}
</div>

<style>
  .row {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  .icons button {
    width: 2.6rem;
    height: 2.6rem;
    padding: 0;
    border-radius: 50%;
    display: grid;
    place-items: center;
  }
  .on {
    border-color: var(--accent);
    color: var(--accent);
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
    font-size: 0.85rem;
  }
</style>
