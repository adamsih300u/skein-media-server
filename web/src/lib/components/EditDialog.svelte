<script lang="ts">
  import type { ItemEditor } from "../api/client";
  import { getAdminTags, getItemEdit, setAdminTags, setItemEdit } from "../api/editEndpoints";
  import "../dialog.css";
  import { EDIT_FIELDS, toDraft, toEdit, type Draft, type EditField } from "../itemEdit";

  // Admin editing of one item's details and visibility tags. The page's
  // More menu calls show(); the dialog has no button of its own.
  interface Props {
    itemId: string;
    onsaved: () => void;
  }
  const { itemId, onsaved }: Props = $props();

  let dialog: HTMLDialogElement;
  let editor = $state<ItemEditor | undefined>(undefined);
  let draft = $state<Draft | undefined>(undefined);
  let reset = $state<EditField[]>([]);
  let tags = $state("");
  let savedTags = "";
  let busy = $state(false);
  let error = $state<string | null>(null);

  const inFiles = (key: EditField): boolean => (editor?.fromFiles as readonly string[] | undefined)?.includes(key) ?? false;
  const shown = $derived(EDIT_FIELDS.filter((f) => !inFiles(f.key)));
  const elsewhere = $derived(EDIT_FIELDS.filter((f) => inFiles(f.key)).map((f) => f.label.replace(/ \(.*\)/, "")));

  async function run(fn: () => Promise<void>): Promise<void> {
    busy = true;
    error = null;
    try {
      await fn();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  export async function show(): Promise<void> {
    editor = draft = undefined;
    reset = [];
    dialog.showModal();
    await run(async () => {
      const [next, list] = await Promise.all([getItemEdit(itemId), getAdminTags(itemId)]);
      editor = next;
      draft = toDraft(next);
      tags = savedTags = list.join(", ");
    });
  }

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    await run(async () => {
      if (!editor || !draft) return;
      const saved = await setItemEdit(itemId, toEdit(editor, draft, new Set(reset)));
      let warning = saved.nfoWarning;
      if (tags !== savedTags) {
        const next = await setAdminTags(itemId, tags.split(",").map((t) => t.trim()).filter(Boolean));
        warning = next.nfoWarning ?? warning;
        savedTags = tags;
      }
      onsaved();
      // The edit is saved either way; stay open so the warning is read.
      if (warning) {
        editor = saved;
        draft = toDraft(saved);
        reset = [];
        throw new Error(`Saved in Skein. ${warning}`);
      }
      dialog.close();
    });
  }
</script>

<dialog class="editor" bind:this={dialog} aria-label="Edit details">
  <form onsubmit={save}>
    <h3>Edit details</h3>
    {#if editor && draft}
      {#if elsewhere.length}
        <p class="muted">{elsewhere.join(", ")}: saved in the music files. Use Edit file tags on an album or track.</p>
      {/if}
      {#each shown as field (field.key)}
        {@const undone = reset.includes(field.key)}
        <label>
          <span>
            {field.label}
            {#if editor.edited[field.key] !== undefined}
              <button type="button" class="undo" onclick={() => (reset = undone ? reset.filter((k) => k !== field.key) : [...reset, field.key])}>
                {undone ? "Keep my edit" : "Undo my edit"}
              </button>
            {/if}
          </span>
          {#if field.long}
            <textarea bind:value={draft[field.key]} rows="5" disabled={undone}></textarea>
          {:else}
            <input bind:value={draft[field.key]} disabled={undone} />
          {/if}
        </label>
      {/each}
      <label>
        <span>Visibility tags (comma separated)</span>
        <input bind:value={tags} />
      </label>
    {/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="buttons">
      <button type="button" onclick={() => dialog.close()}>Cancel</button>
      <button class="primary" disabled={busy || !draft}>Save</button>
    </div>
  </form>
</dialog>


<style>
  .undo {
    border: 0;
    background: none;
    padding: 0 0.5rem;
    text-decoration: underline;
    cursor: pointer;
  }
</style>
