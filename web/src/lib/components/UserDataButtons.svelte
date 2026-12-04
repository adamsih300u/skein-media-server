<script lang="ts">
  import type { UserData } from "../api/client";
  import { setFavorite, setPlayed } from "../api/endpoints";

  // Watched and favorite toggles for the signed-in user only.
  interface Props {
    itemId: string;
    data: UserData | undefined;
    folder: boolean;
  }
  const { itemId, data, folder }: Props = $props();

  let current = $state<UserData | undefined>(undefined);
  let busy = $state(false);
  let error = $state<string | null>(null);
  const shown = $derived(current ?? data);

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

<div class="row">
  <button
    class:on={shown?.played}
    disabled={busy}
    aria-pressed={shown?.played ?? false}
    onclick={() => toggle(() => setPlayed(itemId, !shown?.played))}
  >
    {shown?.played ? "Watched" : folder ? "Mark all watched" : "Mark watched"}
  </button>
  <button
    class:on={shown?.isFavorite}
    disabled={busy}
    aria-pressed={shown?.isFavorite ?? false}
    onclick={() => toggle(() => setFavorite(itemId, !shown?.isFavorite))}
  >
    {shown?.isFavorite ? "Favorite" : "Add to favorites"}
  </button>
  {#if folder && shown?.unplayedCount}<span class="muted">{shown.unplayedCount} unwatched</span>{/if}
  {#if error}<span class="error">{error}</span>{/if}
</div>

<style>
  .row {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
    margin: 0 0 1.25rem;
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
