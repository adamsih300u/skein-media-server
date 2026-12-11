<script lang="ts">
  import type { Backup } from "../api/client";
  import "../dialog.css";

  interface Props {
    /** Called after the admin types the name and confirms. */
    onrestore: (name: string) => Promise<void>;
  }
  const { onrestore }: Props = $props();

  let dialog = $state<HTMLDialogElement>();
  let target = $state<Backup | undefined>(undefined);
  let typed = $state("");
  let busy = $state(false);
  let error = $state<string | null>(null);

  export function show(backup: Backup): void {
    target = backup;
    typed = "";
    error = null;
    dialog?.showModal();
  }

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!target) return;
    busy = true;
    error = null;
    try {
      await onrestore(target.name);
      dialog?.close();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<dialog class="editor" bind:this={dialog} aria-label="Restore a backup">
  {#if target}
    <form onsubmit={submit}>
      <h3>Restore this backup</h3>
      <p>
        Restoring replaces the database and settings with {target.name}. Playback history after
        {new Date(target.createdAt).toLocaleString()} is lost.
      </p>
      <p class="muted">The server makes a safety backup, ends all sessions and restarts.</p>
      <label>
        Type the backup name to confirm
        <input bind:value={typed} spellcheck="false" autocomplete="off" />
      </label>
      {#if error}<p class="error">{error}</p>{/if}
      <div class="buttons">
        <button type="button" onclick={() => dialog?.close()}>Cancel</button>
        <button class="primary" disabled={busy || typed !== target.name}>Restore</button>
      </div>
    </form>
  {/if}
</dialog>
