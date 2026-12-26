<script lang="ts">
  import type { Collection, TagCount } from "../api/client";
  import { createCollection, deleteCollection, listCollections, listCollectionTags, updateCollection } from "../api/collectionEndpoints";

  // Admin: make a collection from a tag (ADR 0094).
  let list = $state<Collection[]>([]);
  let tags = $state<TagCount[]>([]);
  let editing = $state<string | null>(null);
  let name = $state("");
  let tag = $state("");
  let busy = $state(false);
  let error = $state<string | null>(null);

  // A tag has one collection, so the list offers the free ones and the one being edited.
  const free = $derived(tags.filter((t) => !list.some((c) => c.tag === t.tag && c.id !== editing)));

  async function refresh(): Promise<void> {
    [list, tags] = await Promise.all([listCollections(true), listCollectionTags()]);
  }

  async function run(work: () => Promise<unknown>): Promise<void> {
    busy = true;
    error = null;
    try {
      await work();
      edit(null);
      await refresh();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  function edit(c: Collection | null): void {
    editing = c?.id ?? null;
    name = c?.name ?? "";
    tag = c?.tag ?? "";
  }

  function save(e: SubmitEvent): void {
    e.preventDefault();
    const id = editing;
    void run(() => (id ? updateCollection(id, { name, tag }) : createCollection({ name, tag })));
  }

  function remove(c: Collection): void {
    if (confirm(`Delete the collection ${c.name}? Its titles and their tag stay.`)) void run(() => deleteCollection(c.id));
  }

  $effect(() => {
    refresh().catch((e: unknown) => (error = e instanceof Error ? e.message : String(e)));
  });
</script>

<h2>Collections</h2>
<p class="muted">A collection shows every movie and show with one tag. People find it in the Collections library.</p>
{#if list.length > 0}
  <table>
    <tbody>
      {#each list as c (c.id)}
        <tr>
          <td><strong>{c.name}</strong><br /><span class="muted">{c.tag}</span></td>
          <td>{c.itemCount}</td>
          <td class="actions">
            <button type="button" disabled={busy} onclick={() => edit(c)}>Edit</button>
            <button type="button" disabled={busy} onclick={() => remove(c)}>Delete</button>
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}
<form onsubmit={save}>
  <label>
    Tag
    <select bind:value={tag} required>
      <option value="" disabled>Choose a tag</option>
      {#each free as t (t.tag)}<option value={t.tag}>{t.tag} ({t.count})</option>{/each}
    </select>
  </label>
  <label>Name <input bind:value={name} required maxlength="80" placeholder="Christmas" /></label>
  {#if error}<p class="error">{error}</p>{/if}
  <div class="actions">
    <button class="primary" disabled={busy}>{editing ? "Save" : "Add collection"}</button>
    {#if editing}<button type="button" onclick={() => edit(null)}>Cancel</button>{/if}
  </div>
</form>

<style>
  table {
    width: 100%;
    margin-bottom: 1rem;
    border-collapse: collapse;
  }
  td {
    padding: 0.6rem 0.75rem 0.6rem 0;
    border-bottom: 1px solid var(--line);
    vertical-align: top;
  }
  .actions {
    white-space: nowrap;
  }
  form {
    display: grid;
    gap: 1rem;
    max-width: 28rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
