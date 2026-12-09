<script lang="ts">
  import type { Account, AccountPatch, Library } from "../api/client";
  import { clearBudget, deleteUser, resetPassword, setBudget, updateUser } from "../api/endpoints";
  import { href } from "../router.svelte";
  import { ago } from "../when";
  import BudgetEditor from "./BudgetEditor.svelte";
  import TagListEditor from "./TagListEditor.svelte";

  // One account: rights, library access, password reset and delete.
  interface Props {
    user: Account;
    libraries: Library[];
    self: boolean;
    onchange: () => void;
  }
  const { user, libraries, self, onchange }: Props = $props();

  let open = $state(false);
  let pw = $state("");
  let error = $state<string | null>(null);
  let note = $state<string | null>(null);
  let busy = $state(false);

  async function run(task: () => Promise<unknown>, done: string | null = null): Promise<void> {
    busy = true;
    error = null;
    note = null;
    try {
      await task();
      note = done;
      onchange();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  const patch = (p: AccountPatch): Promise<void> => run(() => updateUser(user.id, p));

  // Live TV is granted like a library, so it is listed with them.
  const access = $derived([
    ...libraries.filter((l) => user.libraries.includes(l.id)).map((l) => l.name),
    ...(user.liveTv ? ["Live TV"] : []),
  ]);

  function toggleLibrary(id: string, on: boolean): void {
    const next = on ? [...user.libraries, id] : user.libraries.filter((l) => l !== id);
    void patch({ allLibraries: false, libraries: next });
  }

  function reset(e: SubmitEvent): void {
    e.preventDefault();
    void run(() => resetPassword(user.id, pw), "Password changed; their sessions were signed out.");
    pw = "";
  }

  function remove(): void {
    if (confirm(`Delete ${user.name}? Their watch history goes too.`)) void run(() => deleteUser(user.id));
  }
</script>

<tr class:disabled={user.disabled}>
  <td><strong>{user.name}</strong>{#if self}<span class="muted"> (you)</span>{/if}</td>
  <td>{user.isAdmin ? "Admin" : "User"}{user.disabled ? ", disabled" : ""}</td>
  <td class="muted">
    {user.allLibraries
      ? "All libraries"
      : access.join(", ") || "No libraries"}{user.allowTags.length + user.blockTags.length > 0 ? " · tag rules" : ""}{user.languageFilter ? " · language filter" : ""}{user.budget ? ` · ${user.budget.maxMinutes} min per ${user.budget.windowHours} h` : ""}
  </td>
  <td class="seen">
    <div>{user.lastActiveAt ? ago(user.lastActiveAt) : "No record"}</div>
    {#if user.lastSignInAt}<div class="muted">Signed in {ago(user.lastSignInAt).replace(/^(Just|Yesterday)/, (w) => w.toLowerCase())}</div>{/if}
  </td>
  <td class="actions">
    <a href={href(`/admin/users/${user.id}`)}>History</a>
    <button onclick={() => (open = !open)}>{open ? "Close" : "Edit"}</button>
  </td>
</tr>
{#if open}
  <tr>
    <td colspan="5">
      <div class="edit">
        <label class="check">
          <input type="checkbox" checked={user.isAdmin} disabled={busy} onchange={(e) => patch({ isAdmin: e.currentTarget.checked })} />
          Admin (manages libraries and accounts; the limits below only narrow what they browse)
        </label>
        {#if !self}
          <label class="check">
            <input type="checkbox" checked={user.disabled} disabled={busy} onchange={(e) => patch({ disabled: e.currentTarget.checked })} />
            Disabled (signs them out everywhere)
          </label>
        {/if}
        <label class="check">
          <input type="checkbox" checked={user.podcasts} disabled={busy} onchange={(e) => patch({ podcasts: e.currentTarget.checked })} />
          Podcasts (they follow their own feeds; the server downloads the latest episodes)
        </label>
        <label class="check">
          <input type="checkbox" checked={user.languageFilter} disabled={busy} onchange={(e) => patch({ languageFilter: e.currentTarget.checked })} />
          Language filter (mutes swearing in analyzed titles)
        </label>
        <fieldset>
          <legend>Libraries</legend>
          <label class="check">
            <input type="checkbox" checked={user.allLibraries} disabled={busy} onchange={(e) => patch({ allLibraries: e.currentTarget.checked })} />
            All libraries, including new ones
          </label>
          {#if !user.allLibraries}
            {#each libraries as lib (lib.id)}
              <label class="check">
                <input type="checkbox" checked={user.libraries.includes(lib.id)} disabled={busy} onchange={(e) => toggleLibrary(lib.id, e.currentTarget.checked)} />
                {lib.name}
              </label>
            {/each}
            <label class="check">
              <input type="checkbox" checked={user.liveTv || user.isAdmin} disabled={busy || user.isAdmin} onchange={(e) => patch({ liveTv: e.currentTarget.checked })} />
              Live TV{user.isAdmin ? " (admins can always watch)" : ""}
            </label>
          {/if}
          <p class="muted">Live TV shows every channel you have not hidden. Tag rules do not filter broadcasts.</p>
        </fieldset>
        <TagListEditor
          label="Allowed tags"
          hint="When set, only titles with one of these NFO tags are shown."
          tags={user.allowTags}
          disabled={busy}
          onchange={(allowTags) => patch({ allowTags })}
        />
        <TagListEditor
          label="Blocked tags"
          hint="Titles with any of these NFO tags are hidden, even if allowed."
          tags={user.blockTags}
          disabled={busy}
          onchange={(blockTags) => patch({ blockTags })}
        />
        <BudgetEditor
          budget={user.budget}
          disabled={busy}
          onsave={(l) => run(() => setBudget(user.id, l))}
          onclear={() => run(() => clearBudget(user.id))}
        />
        <form onsubmit={reset}>
          <input type="password" bind:value={pw} minlength="8" required autocomplete="new-password" placeholder="New password" aria-label="New password" />
          <button disabled={busy}>Set password</button>
        </form>
        {#if !self}<button class="danger" disabled={busy} onclick={remove}>Delete account</button>{/if}
        {#if error}<p class="error">{error}</p>{/if}
        {#if note}<p class="muted">{note}</p>{/if}
      </div>
    </td>
  </tr>
{/if}

<style>
  td {
    padding: 0.6rem 0.75rem 0.6rem 0;
    border-bottom: 1px solid var(--line);
    vertical-align: middle;
  }
  .seen,
  .actions {
    white-space: nowrap;
  }
  .actions a {
    margin-right: 0.75rem;
  }
  .disabled td {
    opacity: 0.6;
  }
  .edit {
    display: grid;
    gap: 0.6rem;
    max-width: 30rem;
  }
  .check {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
  fieldset {
    border: 1px solid var(--line);
    border-radius: 0.35rem;
    display: grid;
    gap: 0.4rem;
  }
  form {
    display: flex;
    gap: 0.5rem;
  }
  .danger {
    justify-self: start;
    color: var(--error);
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
