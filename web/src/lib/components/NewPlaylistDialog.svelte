<script lang="ts">
  interface Props {
    /** Called with the trimmed name after the dialog closes. */
    oncreate: (name: string) => void | Promise<void>;
  }
  const { oncreate }: Props = $props();

  let dialog = $state<HTMLDialogElement>();
  let name = $state("");

  export function show(): void {
    name = "";
    dialog?.showModal();
  }

  function submit(e: SubmitEvent): void {
    e.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    dialog?.close();
    void oncreate(trimmed);
  }
</script>

<dialog bind:this={dialog} aria-label="New playlist">
  <form onsubmit={submit}>
    <label>
      Playlist name
      <input bind:value={name} required maxlength="120" />
    </label>
    <div class="actions">
      <button type="button" class="link" onclick={() => dialog?.close()}>Cancel</button>
      <button type="submit">Create</button>
    </div>
  </form>
</dialog>

<style>
  dialog {
    background: var(--panel);
    color: inherit;
    border: 1px solid var(--line);
    border-radius: 0.6rem;
    padding: 1rem;
  }
  dialog::backdrop {
    background: #0008;
  }
  form {
    display: grid;
    gap: 0.8rem;
    min-width: 18rem;
  }
  label {
    display: grid;
    gap: 0.3rem;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
</style>
