<script lang="ts">
  import type { AbsImportResult } from "../api/client";
  import { importAudiobookshelf } from "../api/endpoints";
  import { absImport } from "../books/absExport";

  // One-time move of your Audiobookshelf progress and bookmarks. The files
  // are read here in the browser; only the few fields needed are sent.
  let me = $state<File | undefined>();
  let items = $state<File | undefined>();
  let busy = $state(false);
  let error = $state<string | null>(null);
  let result = $state<AbsImportResult | null>(null);

  const pick = (e: Event): File | undefined => (e.currentTarget as HTMLInputElement).files?.[0];

  async function run(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!me || !items) return;
    busy = true;
    error = null;
    result = null;
    try {
      result = await importAudiobookshelf(absImport(await me.text(), await items.text()));
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<h2>Import from Audiobookshelf</h2>
<p class="muted">
  Moves where you are in each book, finished books and bookmarks. In Audiobookshelf, open
  <code>/api/me</code> and <code>/api/libraries/&lt;library id&gt;/items?limit=0</code> (while signed in, or with your API
  token) and save each reply as a file. Books you have already started here are left alone, and importing twice adds nothing.
</p>
<form onsubmit={run}>
  <label>Your user (/api/me) <input type="file" accept=".json,application/json" required onchange={(e) => (me = pick(e))} /></label>
  <label>The library's items <input type="file" accept=".json,application/json" required onchange={(e) => (items = pick(e))} /></label>
  <button disabled={busy || !me || !items}>{busy ? "Importing…" : "Import"}</button>
</form>
{#if error}<p class="error">{error}</p>{/if}
{#if result}
  <p class="muted">
    Found {result.matched} {result.matched === 1 ? "book" : "books"} here ({result.unmatched} not found).
    Added {result.positions} {result.positions === 1 ? "place" : "places"} and {result.bookmarks}
    {result.bookmarks === 1 ? "bookmark" : "bookmarks"}; {result.kept} already started here, left as they were.
  </p>
{/if}

<style>
  form {
    display: grid;
    gap: 0.8rem;
    justify-items: start;
  }
  label {
    display: grid;
    gap: 0.3rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
