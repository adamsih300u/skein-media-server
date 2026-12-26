<script lang="ts">
  import type { Library } from "../lib/api/client";
  import { getSystemInfo, listLibraries } from "../lib/api/endpoints";
  import AppearanceAdmin from "../lib/components/AppearanceAdmin.svelte";
  import Attribution from "../lib/components/Attribution.svelte";
  import CollectionsAdmin from "../lib/components/CollectionsAdmin.svelte";
  import LiveTvAdmin from "../lib/components/livetv/LiveTvAdmin.svelte";
  import LanguageAdmin from "../lib/components/language/LanguageAdmin.svelte";
  import LibrariesAdmin from "../lib/components/LibrariesAdmin.svelte";
  import BackupsAdmin from "../lib/components/BackupsAdmin.svelte";
  import NetworkSettings from "../lib/components/NetworkSettings.svelte";
  import NowPlaying from "../lib/components/NowPlaying.svelte";
  import KeysAdmin from "../lib/components/KeysAdmin.svelte";
  import ServerCard from "../lib/components/ServerCard.svelte";
  import WorkersAdmin from "../lib/components/WorkersAdmin.svelte";
  import ConvertSection from "../lib/components/convert/ConvertSection.svelte";
  import TranscodeAdmin from "../lib/components/TranscodeAdmin.svelte";
  import TranscodeSettings from "../lib/components/TranscodeSettings.svelte";
  import TabBar, { type Tab } from "../lib/components/TabBar.svelte";
  import UserHistory from "../lib/components/UserHistory.svelte";
  import UsersAdmin from "../lib/components/UsersAdmin.svelte";
  import { type AdminTab, href } from "../lib/router.svelte";

  interface Props {
    tab: AdminTab;
    /** Users tab: the account whose watch history is open. */
    user?: string | undefined;
  }
  const { tab, user }: Props = $props();

  const labels: Record<AdminTab, string> = {
    playing: "Now Playing",
    libraries: "Libraries",
    users: "Users",
    language: "Language filter",
    livetv: "Live TV",
    keys: "API keys",
    appearance: "Appearance",
    transcode: "Transcode",
    workers: "Workers",
    network: "Network",
    server: "Server",
  };
  const tabs: Tab[] = (Object.keys(labels) as AdminTab[]).map((id) => ({
    id,
    label: labels[id],
    href: href(`/admin/${id}`),
  }));

  let libraries = $state<Library[]>([]);
  const info = getSystemInfo();

  async function refresh(): Promise<void> {
    libraries = await listLibraries(true);
  }

  const busyStates = ["queued", "running"];
  const active = $derived(
    libraries.some((l) => busyStates.includes(l.scan?.state ?? "") || busyStates.includes(l.art?.state ?? "")),
  );
  $effect(() => {
    void refresh();
  });
  $effect(() => {
    if (!active) return;
    const t = setInterval(() => void refresh(), 1500);
    return () => clearInterval(t);
  });
</script>

<main>
  <h1>Admin</h1>
  <TabBar {tabs} active={tab} label="Admin sections" />

  <div class="section">
    {#if tab === "playing"}
      <NowPlaying />
    {:else if tab === "libraries"}
      <LibrariesAdmin {libraries} {refresh} />
      <CollectionsAdmin />
    {:else if tab === "users" && user}
      {#key user}<UserHistory id={user} />{/key}
    {:else if tab === "users"}
      <UsersAdmin {libraries} />
    {:else if tab === "language"}
      <LanguageAdmin />
    {:else if tab === "livetv"}
      <LiveTvAdmin />
    {:else if tab === "keys"}
      <KeysAdmin />
    {:else if tab === "appearance"}
      <AppearanceAdmin />
    {:else if tab === "transcode"}
      <TranscodeSettings />
      <TranscodeAdmin />
      <ConvertSection />
    {:else if tab === "workers"}
      <WorkersAdmin />
    {:else if tab === "network"}
      <NetworkSettings />
    {:else}
      {#await info then server}
        <ServerCard {server} />
        <Attribution providers={server.providers} />
        <BackupsAdmin />
      {/await}
    {/if}
  </div>
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  /* The tabs span the page; forms stay a readable width. */
  .section {
    max-width: 56rem;
  }
  h1 {
    margin-top: 0;
  }
</style>
