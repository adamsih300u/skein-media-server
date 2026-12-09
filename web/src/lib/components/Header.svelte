<script lang="ts">
  import AccountMenu from "./AccountMenu.svelte";
  import BackButton from "./BackButton.svelte";
  import IconLink from "./IconLink.svelte";
  import SkeinMark from "./SkeinMark.svelte";
  import { liveTvAccess } from "../livetv/access.svelte";
  import { podcastAccess } from "../podcasts/access.svelte";
  import { preferences } from "../preferences.svelte";
  import { userLook } from "../userLook.svelte";
  import { href, router } from "../router.svelte";
  import { wrappedLabel } from "../wrapped";

  let q = $state(router.route.name === "search" ? router.route.q : "");
  let input = $state<HTMLInputElement>();

  function search(e: SubmitEvent): void {
    e.preventDefault();
    const term = q.trim();
    if (term) router.go(href(`/search?q=${encodeURIComponent(term)}`));
  }

  $effect(() => {
    void podcastAccess.refresh();
    void liveTvAccess.refresh();
    void preferences.refresh();
    void userLook.refresh();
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
  <!-- Always takes its space, so the logo and search never move. -->
  <div class="back-slot">
    {#if router.route.name !== "home"}<BackButton />{/if}
  </div>
  <form role="search" onsubmit={search}>
    <input bind:this={input} bind:value={q} type="search" placeholder="Search  ( / )" aria-label="Search" />
  </form>
  <nav>
    {#if preferences.wrapped}<a class="pill" href={href("/wrapped")}>{wrappedLabel()}</a>{/if}
    {#if liveTvAccess.enabled}<IconLink href={href("/live")} icon="tv" label="Live TV" />{/if}
    {#if podcastAccess.enabled}<IconLink href={href("/podcasts")} icon="podcasts" label="Podcasts" />{/if}
    <AccountMenu />
  </nav>
</header>

<style>
  header {
    position: sticky;
    top: 0;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 2rem;
    background: color-mix(in srgb, var(--bg) 88%, transparent);
    backdrop-filter: blur(8px);
    border-bottom: 1px solid var(--line);
  }
  .brand {
    display: flex;
    line-height: 0;
  }
  .back-slot {
    flex: none;
    width: 2.5rem;
    height: 2.5rem;
  }
  form {
    flex: 1;
    max-width: 28rem;
  }
  input {
    width: 100%;
  }
  .pill {
    padding: 0.4rem 0.9rem;
    border-radius: 999px;
    font-size: 0.85rem;
    font-weight: 600;
    white-space: nowrap;
    text-decoration: none;
    color: var(--text);
    background: var(--panel);
    border: 1px solid var(--line);
  }
  .pill:hover {
    border-color: var(--text);
  }
  nav {
    margin-left: auto;
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
  /* Phones: give the space back to search. */
  @media (max-width: 600px) {
    header {
      gap: 0.5rem;
      padding-inline: 0.75rem;
    }
  }
</style>
