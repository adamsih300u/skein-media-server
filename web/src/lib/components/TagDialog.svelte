<script lang="ts">
  import type { MusicTagState } from "../api/client";
  import { getMusicTags, writeMusicTags } from "../api/editEndpoints";
  import "../dialog.css";
  import { TAG_FIELDS, tagChanges, tagDraft, type TagDraft } from "../musicTags";

  // Admin editing of the tags inside music files. The page's More menu
  // calls show(); the dialog has no button of its own.
  interface Props {
    itemId: string;
    album: boolean;
    onsaved: () => void;
  }
  const { itemId, album, onsaved }: Props = $props();

  let dialog: HTMLDialogElement;
  let state_ = $state<MusicTagState | undefined>(undefined);
  let draft = $state<TagDraft | undefined>(undefined);
  let busy = $state(false);
  let error = $state<string | null>(null);

  const fields = $derived(TAG_FIELDS.filter((f) => !album || !f.trackOnly));
  const job = $derived(state_?.job);

  const message = (e: unknown): string => (e instanceof Error ? e.message : String(e));

  export async function show(): Promise<void> {
    state_ = draft = undefined;
    error = null;
    busy = false;
    dialog.showModal();
    try {
      state_ = await getMusicTags(itemId);
      draft = tagDraft(state_.current);
    } catch (e) {
      error = message(e);
    }
  }

  // Waits for the scanner to finish writing, showing its progress.
  async function follow(): Promise<void> {
    while (dialog.open && (state_?.job?.state === "queued" || state_?.job?.state === "running")) {
      await new Promise((done) => setTimeout(done, 1000));
      state_ = await getMusicTags(itemId);
    }
  }

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!state_ || !draft) return;
    busy = true;
    error = null;
    try {
      state_ = await writeMusicTags(itemId, tagChanges(state_.current, draft));
      await follow();
      if (state_.job?.state === "failed") error = state_.job.error;
      else if (state_.job?.state === "done") {
        draft = tagDraft(state_.current);
        dialog.close();
        onsaved();
      }
    } catch (e2) {
      error = message(e2);
    } finally {
      busy = false;
    }
  }
</script>

<dialog class="editor" bind:this={dialog} aria-label="Edit file tags">
  <form onsubmit={save}>
    <h3>Edit file tags</h3>
    {#if state_ && draft}
      <p class="muted">
        {#if state_.writable}
          Saving rewrites the tags in {state_.tracks === 1 ? "this file" : `${state_.tracks} files`}. The audio is not changed.
        {:else}
          These files cannot be changed: {state_.reason}.
        {/if}
      </p>
      {#each fields as field (field.key)}
        <label>{field.label}<input bind:value={draft[field.key]} disabled={!state_.writable || busy} /></label>
      {/each}
      <label><span><input type="checkbox" bind:checked={draft.compilation} disabled={!state_.writable || busy} /> Compilation</span></label>
    {/if}
    {#if busy && job}<p class="muted">Writing {job.filesDone} of {job.filesTotal || state_?.tracks}…</p>{/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="buttons">
      <button type="button" onclick={() => dialog.close()}>Close</button>
      <button class="primary" disabled={busy || !state_?.writable}>Save to files</button>
    </div>
  </form>
</dialog>
