<script lang="ts">
  import { setFolderTags } from "../api/editEndpoints";
  import "../dialog.css";

  // Admin: visibility tags for everything in a folder, now and later.
  interface Props {
    libraryId: string;
    folder: string;
    tags: string[];
    onsaved: () => void;
  }
  const { libraryId, folder, tags, onsaved }: Props = $props();

  let dialog: HTMLDialogElement;
  let draft = $state("");
  let busy = $state(false);
  let error = $state<string | null>(null);

  function show(): void {
    draft = tags.join(", ");
    error = null;
    dialog.showModal();
  }

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      await setFolderTags(libraryId, folder, draft.split(",").map((t) => t.trim()).filter(Boolean));
      dialog.close();
      onsaved();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<button type="button" onclick={show}>Folder tags{tags.length ? `: ${tags.join(", ")}` : ""}</button>

<dialog class="editor" bind:this={dialog} aria-label="Folder tags">
  <form onsubmit={save}>
    <h3>Folder tags</h3>
    <p class="muted">Every video in this folder gets these tags, including new ones.</p>
    <label>
      <span>Visibility tags (comma separated)</span>
      <input bind:value={draft} />
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="buttons">
      <button type="button" onclick={() => dialog.close()}>Cancel</button>
      <button class="primary" disabled={busy}>Save</button>
    </div>
  </form>
</dialog>
