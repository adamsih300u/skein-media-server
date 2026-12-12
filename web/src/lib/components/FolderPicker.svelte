<script lang="ts">
  import type { FolderListing } from "../api/client";
  import { browseServerFolders } from "../api/serverEndpoints";
  import "../dialog.css";

  interface Props {
    /** Called with the folder the admin picks. */
    onpick: (path: string) => void;
    /** Folder to open first; the root when empty. */
    start?: string;
  }
  const { onpick, start = "" }: Props = $props();

  let dialog = $state<HTMLDialogElement>();
  let listing = $state<FolderListing | null>(null);
  let error = $state<string | null>(null);
  let busy = $state(false);

  async function go(path: string): Promise<void> {
    busy = true;
    error = null;
    try {
      listing = await browseServerFolders(path);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  export function show(): void {
    dialog?.showModal();
    void go(listing?.path ?? start);
  }

  function pick(): void {
    if (!listing) return;
    onpick(listing.path);
    dialog?.close();
  }
</script>

<dialog class="editor" bind:this={dialog} aria-label="Choose a folder">
  <form method="dialog" onsubmit={(e) => e.preventDefault()}>
    <h3>Choose a folder</h3>
    <p class="path">{listing?.path ?? "/"}</p>
    {#if error}<p class="error">{error}</p>{/if}
    <ul>
      {#if listing?.parent !== undefined && listing}
        <li><button type="button" disabled={busy} onclick={() => go(listing?.parent ?? "")}>.. Up one folder</button></li>
      {/if}
      {#each listing?.folders ?? [] as f (f.path)}
        <li><button type="button" disabled={busy} onclick={() => go(f.path)}>{f.name}</button></li>
      {:else}
        {#if listing && !busy}<li class="muted">No folders here.</li>{/if}
      {/each}
    </ul>
    <div class="buttons">
      <button type="button" onclick={() => dialog?.close()}>Cancel</button>
      <button type="button" class="primary" disabled={!listing || busy || listing.path === "/"} onclick={pick}>
        Use this folder
      </button>
    </div>
  </form>
</dialog>

<style>
  .path {
    font-family: monospace;
    word-break: break-all;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    max-height: 22rem;
    overflow-y: auto;
    border: 1px solid var(--line);
    border-radius: 0.5rem;
  }
  li button {
    width: 100%;
    text-align: left;
    background: none;
    border: 0;
    border-bottom: 1px solid var(--line);
    padding: 0.55rem 0.75rem;
    color: inherit;
  }
  li button:hover,
  li button:focus-visible {
    background: var(--line);
  }
  li.muted {
    padding: 0.75rem;
  }
</style>
