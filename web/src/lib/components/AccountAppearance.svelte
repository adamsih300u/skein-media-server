<script lang="ts">
  import type { CaptionStyle, LibraryChooser, LibraryLayout } from "../api/client";
  import { defaultCaptions } from "../playback/captions";
  import { appearance } from "../appearance.svelte";
  import { userLook } from "../userLook.svelte";
  import CaptionEditor from "./CaptionEditor.svelte";
  import LayoutEditor from "./LayoutEditor.svelte";

  const choosers: { label: string; value: LibraryChooser }[] = [
    { label: "Tiles: a picture for each library", value: "tiles" },
    { label: "Chips: the library name only", value: "chips" },
  ];

  let theme = $state("");
  let chooser = $state<LibraryChooser>("tiles");
  let layout = $state<LibraryLayout[]>([]);
  let allRow = $state(false);
  let captions = $state<CaptionStyle>(defaultCaptions);
  let busy = $state(false);
  let saved = $state(false);
  let error = $state<string | null>(null);

  $effect(() => {
    void userLook.refresh();
  });
  // Start the form from the saved look once it has loaded.
  $effect(() => {
    const look = userLook.current;
    if (!look) return;
    theme = look.theme;
    chooser = look.libraryChooser;
    layout = look.libraries;
    allRow = look.recentlyAddedAll;
    captions = look.captions;
  });

  const themes = $derived(appearance.current?.themes ?? []);
  const serverTheme = $derived(themes.find((t) => t.id === appearance.current?.settings.theme)?.name ?? "default");

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    const look = userLook.current;
    if (!look) return;
    busy = true;
    saved = false;
    error = null;
    try {
      await userLook.save({ ...look, theme, libraryChooser: chooser, libraries: layout, captions, recentlyAddedAll: allRow });
      saved = true;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

{#if userLook.current}
  <form onsubmit={save}>
    <label>
      Theme
      <select bind:value={theme}>
        <option value="">Server default ({serverTheme})</option>
        {#each themes as t (t.id)}<option value={t.id}>{t.name}</option>{/each}
      </select>
    </label>
    <label>
      Library chooser
      <select bind:value={chooser}>
        {#each choosers as c (c.value)}<option value={c.value}>{c.label}</option>{/each}
      </select>
    </label>
    <h2>Libraries on Home</h2>
    <label class="check"><input type="checkbox" bind:checked={allRow} /> Recently added row (all libraries)</label>
    <LayoutEditor entries={layout} onchange={(next) => (layout = next)} />
    <h2>Subtitles</h2>
    <CaptionEditor value={captions} onchange={(next) => (captions = next)} />
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button class="primary" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved. Your other apps pick it up on their next load.</span>{/if}
    </div>
  </form>
{/if}

<style>
  form {
    display: grid;
    gap: 1rem;
    max-width: 40rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  h2 {
    margin: 0.5rem 0 0;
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
  label.check {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
</style>
