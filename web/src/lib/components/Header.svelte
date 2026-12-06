<script lang="ts">
  import { logout } from "../api/endpoints";
  import SkeinMark from "./SkeinMark.svelte";
  import { podcastAccess } from "../podcasts/access.svelte";
  import { preferences } from "../preferences.svelte";
  import { href, router } from "../router.svelte";
  import { session } from "../session.svelte";

  let q = $state(router.route.name === "search" ? router.route.q : "");
  let input = $state<HTMLInputElement>();

  function search(e: SubmitEvent): void {
    e.preventDefault();
    const term = q.trim();
    if (term) router.go(href(`/search?q=${encodeURIComponent(term)}`));
  }

  async function signOut(): Promise<void> {
    await logout().catch(() => {});
    session.signOut();
  }

  $effect(() => {
    void podcastAccess.refresh();
    void preferences.refresh();
  });

  // "/" jumps to search from anywhere, like most media apps.
  function onKey(e: KeyboardEvent): void {
    const typing = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement;
    if (e.key === "/" && !typing) {
      e.preventDefault();
      input?.focus();
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<header>
  <a class="brand" href={href("/")} aria-label="Skein home"><SkeinMark size={36} compact /></a>
  <form role="search" onsubmit={search}>
    <input bind:this={input} bind:value={q} type="search" placeholder="Search  ( / )" aria-label="Search" />
  </form>
  <nav>
    {#if preferences.wrapped}<a href={href("/wrapped")}>Wrapped</a>{/if}
    {#if podcastAccess.enabled}<a href={href("/podcasts")}>Podcasts</a>{/if}
    {#if session.user?.isAdmin}<a href={href("/admin")}>Admin</a>{/if}
    <a href={href("/account")}>Account</a>
    <button class="link" onclick={signOut}>Sign out {session.user?.name}</button>
  </nav>
</header>

<style>
  header {
    position: sticky;
    top: 0;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: 1.5rem;
    padding: 0.75rem 2rem;
    background: color-mix(in srgb, var(--bg) 88%, transparent);
    backdrop-filter: blur(8px);
    border-bottom: 1px solid var(--line);
  }
  .brand {
    display: flex;
    line-height: 0;
  }
  form {
    flex: 1;
    max-width: 28rem;
  }
  input {
    width: 100%;
  }
  nav {
    margin-left: auto;
    display: flex;
    gap: 1.25rem;
    align-items: center;
  }
  nav a,
  .link {
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>
