<script lang="ts">
  import type { RecommendTargets } from "../api/client";
  import { endRecommendation, getRecommendTargets, recommendItem } from "../api/endpoints";

  // Recommend an item to someone who can see it. The server decides who is
  // listed; this only shows the list.
  interface Props {
    itemId: string;
  }
  const { itemId }: Props = $props();

  let dialog: HTMLDialogElement;
  let targets = $state<RecommendTargets | undefined>(undefined);
  let to = $state("");
  let note = $state("");
  let busy = $state(false);
  let message = $state<string | null>(null);
  let failed = $state(false);

  const sentTo = $derived(new Set(targets?.sent.map((s) => s.to.id)));
  const open = $derived((targets?.candidates ?? []).filter((c) => !sentTo.has(c.id)));

  async function show(): Promise<void> {
    message = null;
    failed = false;
    dialog.showModal();
    await run(async () => {
      targets = await getRecommendTargets(itemId);
      to = "";
      note = "";
    });
  }

  async function run(fn: () => Promise<void>): Promise<void> {
    busy = true;
    try {
      await fn();
    } catch (e) {
      failed = true;
      message = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  async function send(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    await run(async () => {
      await recommendItem(itemId, to, note.trim());
      targets = await getRecommendTargets(itemId);
      to = note = "";
      failed = false;
      message = "Sent.";
    });
  }

  async function withdraw(id: string): Promise<void> {
    await run(async () => {
      await endRecommendation(id);
      targets = await getRecommendTargets(itemId);
      failed = false;
      message = "Withdrawn.";
    });
  }
</script>

<button type="button" onclick={show} aria-label="Recommend to someone" title="Recommend to someone">
  <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
    <path d="M4 12l16-7-6 16-3-7z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" />
  </svg>
</button>

<dialog bind:this={dialog} aria-label="Recommend">
  <form onsubmit={send}>
    <h3>Recommend to someone</h3>
    {#if targets && open.length === 0 && targets.sent.length === 0}
      <p class="muted">No one else can see this title and take recommendations.</p>
    {/if}
    {#if open.length > 0}
      <fieldset>
        {#each open as person (person.id)}
          <label><input type="radio" name="to" value={person.id} bind:group={to} /> {person.name}</label>
        {/each}
      </fieldset>
      <label class="note">Note (optional)
        <textarea bind:value={note} maxlength="280" rows="2"></textarea>
      </label>
    {/if}
    {#if targets && targets.sent.length > 0}
      <ul class="sent">
        {#each targets.sent as s (s.id)}
          <li>
            <span>Sent to {s.to.name}</span>
            <button type="button" disabled={busy} onclick={() => withdraw(s.id)}>Withdraw</button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if message}<p class:error={failed} class:muted={!failed}>{message}</p>{/if}
    <div class="buttons">
      <button type="button" onclick={() => dialog.close()}>Close</button>
      {#if open.length > 0}<button class="primary" disabled={busy || !to}>Send</button>{/if}
    </div>
  </form>
</dialog>

<style>
  button[aria-label] {
    width: 2.6rem;
    height: 2.6rem;
    padding: 0;
    border-radius: 50%;
    display: grid;
    place-items: center;
  }
  dialog {
    min-width: min(24rem, 90vw);
    background: var(--panel, #1c1c22);
    color: inherit;
    border: 1px solid var(--border, #333);
    border-radius: 0.75rem;
  }
  dialog::backdrop {
    background: rgb(0 0 0 / 0.6);
  }
  form {
    display: grid;
    gap: 0.9rem;
  }
  h3 {
    margin: 0;
  }
  fieldset {
    border: 0;
    padding: 0;
    margin: 0;
    display: grid;
    gap: 0.4rem;
  }
  .note {
    display: grid;
    gap: 0.3rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .sent {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 0.4rem;
  }
  .sent li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
  }
  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
  .muted {
    color: var(--muted);
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
