<script lang="ts">
  import type { TileStyle } from "../api/client";
  import { appearance } from "../appearance.svelte";

  const styles: { label: string; value: TileStyle }[] = [
    { label: "Posters from the library", value: "posters" },
    { label: "Solid theme colors", value: "colors" },
  ];

  const current = $derived(appearance.current);
  let theme = $state("");
  let tiles = $state<TileStyle>("posters");
  let busy = $state(false);
  let saved = $state(false);
  let error = $state<string | null>(null);

  // Start the form from the saved settings once they've loaded.
  $effect(() => {
    if (!current) return;
    theme = current.settings.theme;
    tiles = current.settings.libraryTiles;
  });

  const swatches = $derived(current?.themes.find((t) => t.id === theme)?.palette.tiles ?? []);

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    saved = false;
    error = null;
    try {
      await appearance.save({ theme, libraryTiles: tiles });
      saved = true;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<h2>Appearance</h2>
{#if current}
  <form onsubmit={save}>
    <label>
      Theme
      <select bind:value={theme}>
        {#each current.themes as t (t.id)}<option value={t.id}>{t.name}</option>{/each}
      </select>
    </label>
    <div class="swatches" aria-hidden="true">
      {#each swatches as c (c)}<span style:background={c}></span>{/each}
    </div>
    <label>
      Library tiles
      <select bind:value={tiles}>
        {#each styles as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
      </select>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button class="primary" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved. Every device picks it up on its next load.</span>{/if}
    </div>
  </form>
{/if}

<style>
  form {
    display: grid;
    gap: 1rem;
    max-width: 28rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .swatches {
    display: flex;
    gap: 0.4rem;
  }
  .swatches span {
    width: 2rem;
    height: 1.2rem;
    border-radius: 0.25rem;
    border: 1px solid var(--line);
  }
  .row {
    display: flex;
    gap: 0.75rem;
    align-items: center;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
