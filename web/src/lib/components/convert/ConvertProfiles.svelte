<script lang="ts">
  import type { ConvertProfile, ConvertProfileInput } from "../../api/client";
  import {
    createConvertProfile,
    deleteConvertProfile,
    listConvertProfiles,
    updateConvertProfile,
  } from "../../api/endpoints";
  import ConvertProfileForm from "./ConvertProfileForm.svelte";
  import { describeProfile, emptyProfile } from "./profileForm";

  let profiles = $state<ConvertProfile[]>([]);
  // null: closed. "new": adding. Otherwise the id being edited.
  let editing = $state<string | null>(null);
  let busy = $state(false);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));
  const current = $derived(profiles.find((p) => p.id === editing));

  async function load(): Promise<void> {
    try {
      profiles = await listConvertProfiles();
    } catch (err) {
      error = message(err);
    }
  }
  $effect(() => {
    void load();
  });

  async function save(v: ConvertProfileInput): Promise<void> {
    busy = true;
    error = null;
    try {
      if (editing === "new") await createConvertProfile(v);
      else if (editing) await updateConvertProfile(editing, v);
      editing = null;
      await load();
    } catch (err) {
      error = message(err);
    } finally {
      busy = false;
    }
  }

  async function remove(p: ConvertProfile): Promise<void> {
    if (!confirm(`Delete "${p.name}"? Its queued jobs are deleted too.`)) return;
    try {
      await deleteConvertProfile(p.id);
      await load();
    } catch (err) {
      error = message(err);
    }
  }
</script>

<h3>Conversion profiles</h3>
{#if editing}
  <ConvertProfileForm
    value={current ?? emptyProfile()}
    zone={profiles[0]?.zone ?? ""}
    {busy}
    {error}
    onsave={(v) => void save(v)}
    oncancel={() => ((editing = null), (error = null))}
  />
{:else}
  <ul>
    {#each profiles as p (p.id)}
      <li>
        <span><strong>{p.name}</strong><small>{describeProfile(p)}</small></span>
        <button class="link" onclick={() => (editing = p.id)}>Edit</button>
        <button class="link" onclick={() => void remove(p)}>Delete</button>
      </li>
    {:else}
      <li class="muted">No profiles. Add one, then right-click a title and choose Add to conversion queue.</li>
    {/each}
  </ul>
  {#if error}<p class="error">{error}</p>{/if}
  <button class="primary" onclick={() => (editing = "new")}>Add profile</button>
{/if}

<style>
  ul {
    list-style: none;
    margin: 0 0 1rem;
    padding: 0;
    display: grid;
    gap: 0.4rem;
    max-width: 40rem;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  li span {
    flex: 1;
    display: grid;
  }
  small,
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
