<script lang="ts">
  import type { Backup, BackupList } from "../api/client";
  import { getSystemInfo } from "../api/endpoints";
  import {
    createBackup,
    deleteBackup,
    downloadBackup,
    getBackups,
    restoreBackup,
    saveBackupKeep,
    uploadBackup,
  } from "../api/backups";
  import { bytes } from "../format";
  import RestoreDialog from "./RestoreDialog.svelte";
  import "./settings-form.css";

  let view = $state<BackupList | null>(null);
  let keep = $state(7);
  let busy = $state<string | null>(null);
  let error = $state<string | null>(null);
  let note = $state<string | null>(null);
  let restarting = $state(false);
  let dialog = $state<RestoreDialog>();
  let poll: ReturnType<typeof setTimeout> | undefined;
  /** A backup is being made, here or in another session. */
  const making = $derived(busy === "make" || view?.running === true);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  function show(next: BackupList): void {
    view = next;
    keep = next.keep;
    clearTimeout(poll);
    if (next.running) poll = setTimeout(() => void load(), 5000);
  }

  async function load(): Promise<void> {
    try {
      show(await getBackups());
    } catch (err) {
      error = message(err);
    }
  }
  $effect(() => {
    void load();
    return () => clearTimeout(poll);
  });

  /** Runs one action, shows what it says and refreshes the list. */
  async function act(label: string, fn: () => Promise<string | void>): Promise<void> {
    busy = label;
    error = note = null;
    try {
      note = (await fn()) ?? null;
      await load();
    } catch (err) {
      error = message(err);
    } finally {
      busy = null;
    }
  }

  const saveKeep = (e: SubmitEvent): void => {
    e.preventDefault();
    void act("keep", async () => {
      show(await saveBackupKeep(keep));
      return "Saved.";
    });
  };

  const onFile = (e: Event): void => {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (file) void act("upload", async () => `Added ${(await uploadBackup(file)).name}.`);
  };

  const remove = (b: Backup): void => {
    if (confirm(`Delete ${b.name}?`)) void act(b.name, () => deleteBackup(b.name));
  };

  /** After the server restarts, the page reloads. */
  async function restore(name: string): Promise<void> {
    await restoreBackup(name, name);
    restarting = true;
    await new Promise((r) => setTimeout(r, 3000));
    for (;;) {
      try {
        await getSystemInfo();
        location.reload();
        return;
      } catch {
        await new Promise((r) => setTimeout(r, 2000));
      }
    }
  }
</script>

<h2>Backups</h2>
{#if restarting}
  <p class="settings">The server is restoring and restarting. This page reloads when it is back.</p>
{:else if view}
  <form class="settings" onsubmit={saveKeep}>
    <label>
      Backups to keep
      <input type="number" min="1" max="60" bind:value={keep} />
    </label>
    <p class="muted">The server makes one every night at 3 AM and deletes the oldest past this number.</p>
    <div class="row">
      <button class="primary" disabled={busy !== null}>Save</button>
    </div>
  </form>

  <div class="settings row">
    <button class="primary" disabled={busy !== null || making} onclick={() => void act("make", async () => `Made ${(await createBackup()).name}.`)}>
      {making ? "Making backup..." : "Back up now"}
    </button>
    <label class="upload">
      <input type="file" accept=".zst" hidden disabled={busy !== null} onchange={onFile} />
      <span class="button">{busy === "upload" ? "Uploading..." : "Upload a backup"}</span>
    </label>
  </div>
  {#if note}<p class="settings muted">{note}</p>{/if}
  {#if error}<p class="settings error">{error}</p>{/if}
  {#if view.lastRestoreError}<p class="settings error">{view.lastRestoreError}</p>{/if}
  {#if view.warning}<p class="settings error">{view.warning}</p>{/if}
  {#if view.notice}<p class="settings muted">{view.notice}</p>{/if}

  <table>
    <thead>
      <tr><th>Backup</th><th>Made</th><th>Kind</th><th>Size</th><th></th></tr>
    </thead>
    <tbody>
      {#each view.backups as b (b.name)}
        <tr>
          <td><code>{b.name}</code></td>
          <td>{new Date(b.createdAt).toLocaleString()}</td>
          <td>{b.kind}</td>
          <td>{bytes(b.sizeBytes)}</td>
          <td class="actions">
            <button disabled={busy !== null} onclick={() => void act(b.name, () => downloadBackup(b.name))}>Download</button>
            <button disabled={busy !== null || !b.restorable} title={b.restorable ? "" : "Made by a newer server"} onclick={() => dialog?.show(b)}>Restore</button>
            <button disabled={busy !== null} onclick={() => remove(b)}>Delete</button>
          </td>
        </tr>
      {:else}
        <tr><td colspan="5" class="muted">No backups yet.</td></tr>
      {/each}
    </tbody>
  </table>
  <p class="settings muted">Folder {view.backupDir}. {bytes(view.freeBytes)} free.</p>
  <RestoreDialog bind:this={dialog} onrestore={restore} />
{:else if error}
  <p class="settings error">{error}</p>
{/if}

<style>
  table {
    border-collapse: collapse;
    margin-bottom: 1rem;
  }
  th,
  td {
    text-align: left;
    padding: 0.4rem 0.9rem 0.4rem 0;
    border-bottom: 1px solid var(--line);
  }
  th {
    color: var(--muted);
    font-weight: 500;
    font-size: 0.85rem;
  }
  .actions {
    display: flex;
    gap: 0.4rem;
  }
  .upload {
    cursor: pointer;
  }
</style>
