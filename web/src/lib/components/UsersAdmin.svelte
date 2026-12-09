<script lang="ts">
  import type { Account, Library } from "../api/client";
  import { createUser, listUsers } from "../api/endpoints";
  import { session } from "../session.svelte";
  import UserRow from "./UserRow.svelte";

  interface Props {
    libraries: Library[];
  }
  const { libraries }: Props = $props();

  let users = $state<Account[]>([]);
  let name = $state("");
  let pw = $state("");
  let admin = $state(false);
  let error = $state<string | null>(null);
  let busy = $state(false);

  async function refresh(): Promise<void> {
    users = await listUsers();
  }
  $effect(() => {
    void refresh();
  });

  async function add(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    error = null;
    try {
      await createUser({ name, password: pw, isAdmin: admin });
      name = "";
      pw = "";
      admin = false;
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<h2>Users</h2>
<table>
  <thead>
    <tr><th>Name</th><th>Role</th><th>Access</th><th>Last active</th><th></th></tr>
  </thead>
  <tbody>
    {#each users as u (u.id)}
      <UserRow user={u} {libraries} self={u.id === session.user?.id} onchange={refresh} />
    {/each}
  </tbody>
</table>
<form onsubmit={add}>
  <input bind:value={name} required placeholder="Name" aria-label="Name" autocomplete="off" />
  <input bind:value={pw} type="password" minlength="8" required placeholder="Password" aria-label="Password" autocomplete="new-password" />
  <label><input type="checkbox" bind:checked={admin} /> Admin</label>
  <button class="primary" disabled={busy}>Add user</button>
</form>
<p class="muted">New users see every library until you narrow their access.</p>
{#if error}<p class="error">{error}</p>{/if}

<style>
  table {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 1rem;
  }
  th {
    text-align: left;
    color: var(--muted);
    font-size: 0.85rem;
    font-weight: 600;
  }
  form {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  label {
    display: flex;
    gap: 0.35rem;
    align-items: center;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
