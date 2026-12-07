<script lang="ts">
  import type { ApiKey, ApiKeyScope } from "../api/client";
  import { createApiKey, deleteApiKey, listApiKeys } from "../api/keyEndpoints";

  interface Props {
    scope: ApiKeyScope;
    /** A name to suggest, for example the app that will use it. */
    suggest: string;
  }
  const { scope, suggest }: Props = $props();

  let keys = $state<ApiKey[]>([]);
  let name = $state("");
  let made = $state<string | null>(null);
  let busy = $state(false);
  let error = $state<string | null>(null);

  const fail = (e: unknown): void => void (error = e instanceof Error ? e.message : String(e));
  const load = (): Promise<void> => listApiKeys().then((all) => void (keys = all.filter((k) => k.scope === scope)), fail);
  $effect(() => void load());

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      made = (await createApiKey(name.trim() || suggest, scope)).key;
      name = "";
      await load();
    } catch (err) {
      fail(err);
    } finally {
      busy = false;
    }
  }

  async function revoke(k: ApiKey): Promise<void> {
    if (!confirm(`"${k.name}" will stop working. Continue?`)) return;
    made = null;
    await deleteApiKey(k.id).then(load, fail);
  }

  const day = (iso: string): string => new Date(iso).toLocaleDateString();
</script>

{#if keys.length}
  <ul>
    {#each keys as k (k.id)}
      <li>
        <span>{k.name}</span>
        <span class="muted">made {day(k.createdAt)}, {k.lastUsedAt ? `last used ${day(k.lastUsedAt)}` : "never used"}</span>
        <button class="link" onclick={() => revoke(k)}>Revoke</button>
      </li>
    {/each}
  </ul>
{/if}
{#if made}
  <p class="new">Copy this key now, it is not shown again: <code>{made}</code></p>
{/if}
{#if error}<p class="error">{error}</p>{/if}
<form onsubmit={add}>
  <input aria-label="Key name" placeholder={suggest} maxlength="80" bind:value={name} />
  <button disabled={busy}>Make a key</button>
</form>

<style>
  ul {
    list-style: none;
    padding: 0;
    display: grid;
    gap: 0.4rem;
  }
  li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 0.75rem;
    align-items: baseline;
  }
  form {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-bottom: 2rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .new code {
    overflow-wrap: anywhere;
    user-select: all;
  }
  .error {
    color: var(--error);
  }
</style>
