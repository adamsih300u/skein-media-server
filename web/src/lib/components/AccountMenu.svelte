<script lang="ts">
  import { logout } from "../api/endpoints";
  import { href } from "../router.svelte";
  import { session } from "../session.svelte";

  let open = $state(false);
  const name = $derived(session.user?.name ?? "");
  const initial = $derived(name.slice(0, 1).toUpperCase() || "?");
  const close = (): void => {
    open = false;
  };

  async function logOut(): Promise<void> {
    close();
    await logout().catch(() => {});
    session.signOut();
  }

  function addUser(): void {
    close();
    session.park();
  }

  function onWindowClick(e: MouseEvent): void {
    if (open && !(e.target as Element | null)?.closest("[data-account]")) close();
  }
</script>

<svelte:window onclick={onWindowClick} onkeydown={(e) => e.key === "Escape" && close()} />

<div class="slot" data-account>
  <button class="avatar" aria-label="Account menu" title={name} aria-haspopup="menu" aria-expanded={open} onclick={() => (open = !open)}>{initial}</button>
  {#if open}
    <div class="menu" role="menu">
      <p class="who">{name}</p>
      <a role="menuitem" href={href("/account")} onclick={close}>User settings</a>
      <a role="menuitem" href={href("/link")} onclick={close}>Sign in a TV</a>
      {#if session.user?.isAdmin}<a role="menuitem" href={href("/admin")} onclick={close}>Server settings</a>{/if}
      <hr />
      <p class="group">Switch user</p>
      {#each session.others as s (s.user.id)}
        <button role="menuitem" onclick={() => session.switchTo(s.user.id)}>{s.user.name}</button>
      {/each}
      <button role="menuitem" onclick={addUser}>Another account…</button>
      <hr />
      <button role="menuitem" onclick={logOut}>Log out</button>
    </div>
  {/if}
</div>

<style>
  .slot {
    position: relative;
  }
  .avatar {
    width: 2.2rem;
    height: 2.2rem;
    padding: 0;
    border-radius: 50%;
    font-weight: 600;
    color: var(--accent-text);
    background: var(--accent);
    border-color: var(--accent);
  }
  .menu {
    position: absolute;
    right: 0;
    top: calc(100% + 0.5rem);
    z-index: 20;
    min-width: 13rem;
    padding: 0.3rem;
    border-radius: 0.7rem;
    background: var(--panel);
    border: 1px solid var(--line);
    box-shadow: 0 8px 24px #0008;
  }
  .menu a,
  .menu button {
    display: block;
    width: 100%;
    box-sizing: border-box;
    padding: 0.45rem 0.8rem;
    border: 0;
    border-radius: 0.45rem;
    background: transparent;
    color: var(--text);
    text-align: left;
    text-decoration: none;
  }
  .menu a:hover,
  .menu button:hover {
    background: var(--line);
  }
  .who,
  .group {
    margin: 0;
    padding: 0.3rem 0.8rem;
    color: var(--muted);
    font-size: 0.8rem;
  }
  .who {
    font-weight: 600;
    color: var(--text);
    font-size: 0.9rem;
  }
  hr {
    margin: 0.3rem 0;
    border: 0;
    border-top: 1px solid var(--line);
  }
</style>
