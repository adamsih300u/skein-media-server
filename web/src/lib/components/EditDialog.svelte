<script lang="ts">
  import type { ItemEditor } from "../api/client";
  import { getAdminTags, getItemEdit, setAdminTags, setItemEdit } from "../api/editEndpoints";
  import { EDIT_FIELDS, toDraft, toEdit, type Draft, type EditField } from "../itemEdit";

  // Admin editing of one item's details and visibility tags.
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

  async function show(): Promise<void> {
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
      await setItemEdit(itemId, toEdit(editor, draft, new Set(reset)));
      if (tags !== savedTags) await setAdminTags(itemId, tags.split(",").map((t) => t.trim()).filter(Boolean));
      dialog.close();
      onsaved();
    });
  }
</script>

<button type="button" onclick={show}>Edit details</button>

<dialog bind:this={dialog} aria-label="Edit details">
  <form onsubmit={save}>
    <h3>Edit details</h3>
    {#if editor && draft}
      {#each EDIT_FIELDS as field (field.key)}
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
  dialog {
    width: min(36rem, 92vw);
    max-height: 85vh;
    background: var(--panel);
    color: inherit;
    border: 1px solid var(--line);
    border-radius: 0.75rem;
  }
  dialog::backdrop {
    background: rgb(0 0 0 / 0.6);
  }
  form {
    display: grid;
    gap: 0.75rem;
  }
  h3 {
    margin: 0;
  }
  label {
    display: grid;
    gap: 0.25rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .undo {
    border: 0;
    background: none;
    padding: 0 0.5rem;
    text-decoration: underline;
    cursor: pointer;
  }
  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
