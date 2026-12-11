<script lang="ts">
  import AccountSettings from "../lib/components/AccountSettings.svelte";
  import AccountAppearance from "../lib/components/AccountAppearance.svelte";
  import AccountLogin from "../lib/components/AccountLogin.svelte";
  import AccountAbout from "../lib/components/AccountAbout.svelte";
  import AccountHome from "../lib/components/AccountHome.svelte";
  import AccountPlayback from "../lib/components/AccountPlayback.svelte";
  import TabBar, { type Tab } from "../lib/components/TabBar.svelte";
  import { type AccountTab, href } from "../lib/router.svelte";
  import { session } from "../lib/session.svelte";

  interface Props {
    tab: AccountTab;
  }
  const { tab }: Props = $props();

  const tabs: Tab[] = [
    { id: "account", label: "Account", href: href("/account") },
    { id: "login", label: "Login", href: href("/account/login") },
    { id: "playback", label: "Playback", href: href("/account/playback") },
    { id: "home", label: "Home", href: href("/account/home") },
    { id: "appearance", label: "Appearance", href: href("/account/appearance") },
    { id: "about", label: "About", href: href("/account/about") },
  ];
</script>

<main>
  <h1>{session.user?.name}</h1>
  <TabBar {tabs} active={tab} label="User settings" />
  {#if tab === "appearance"}
    <AccountAppearance />
  {:else if tab === "playback"}
    <AccountPlayback />
  {:else if tab === "home"}
    <AccountHome />
  {:else if tab === "about"}
    <AccountAbout />
  {:else if tab === "login"}
    <AccountLogin />
  {:else}
    <AccountSettings />
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  h1 {
    margin-top: 0;
  }
</style>
