<script lang="ts">
  import type { ApiKey, ApiKeyScope } from "../api/client";
  import { createApiKey, deleteApiKey, getApiKeySecret, listApiKeys } from "../api/keyEndpoints";
  import CopyButton from "./CopyButton.svelte";

  interface Props {
    scope: ApiKeyScope;
    /** A name to suggest, for example the app that will use it. */
    suggest: string;
  }
  const { scope, suggest }: Props = $props();

  let keys = $state<ApiKey[]>([]);
  let name = $state("");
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
      await createApiKey(name.trim() || suggest, scope);
      name = "";
      await load();
    } catch (err) {
      fail(err);
    } finally {
      busy = false;
    }
  }

  const plural = (n: number): string => (n === 1 ? "1 worker" : `${n} workers`);

  /** The one warning, shown where the admin acts on it. */
  const warning = (k: ApiKey): string =>
    k.workers > 0
      ? `"${k.name}" is used by ${plural(k.workers)}, ${k.workersOnline} connected. They cannot reconnect. Revoke it?`
      : `"${k.name}" will stop working. Revoke it?`;

  async function revoke(k: ApiKey): Promise<void> {
    if (!confirm(warning(k))) return;
    await deleteApiKey(k.id).then(load, fail);
  }

  const day = (iso: string): string => new Date(iso).toLocaleDateString();
</script>

{#if keys.length}
  <ul>
    {#each keys as k (k.id)}
      <li>
        <span>{k.name}</span>
        {#if k.copyable}<CopyButton label="Copy key" value={() => getApiKeySecret(k.id)} />{/if}
        <span class="muted">created {day(k.createdAt)}, {k.lastUsedAt ? `last used ${day(k.lastUsedAt)}` : "never used"}{k.copyable ? "" : ", too old to copy"}</span>
        {#if k.scope === "worker"}
          <span class="muted">{plural(k.workers)}, {k.workersOnline} connected</span>
        {/if}
        <button class="link" onclick={() => revoke(k)}>Revoke</button>
      </li>
    {/each}
  </ul>
{/if}
{#if error}<p class="error">{error}</p>{/if}
<form onsubmit={add}>
  <input aria-label="Key name" placeholder={suggest} maxlength="80" bind:value={name} />
  <button disabled={busy}>Create key</button>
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
  .error {
    color: var(--error);
  }
</style>
