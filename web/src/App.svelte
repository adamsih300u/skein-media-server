<script lang="ts">
  import Header from "./lib/components/Header.svelte";
  import BookBar from "./lib/components/BookBar.svelte";
  import MiniPlayer from "./lib/components/MiniPlayer.svelte";
  import PodcastBar from "./lib/components/PodcastBar.svelte";
  import Splash from "./lib/components/Splash.svelte";
  import { router } from "./lib/router.svelte";
  import { session } from "./lib/session.svelte";
  import AccountView from "./routes/AccountView.svelte";
  import AdminView from "./routes/AdminView.svelte";
  import CollectionView from "./routes/CollectionView.svelte";
  import Home from "./routes/Home.svelte";
  import ItemView from "./routes/ItemView.svelte";
  import PartyView from "./routes/PartyView.svelte";
  import PersonView from "./routes/PersonView.svelte";
  import PodcastsView from "./routes/PodcastsView.svelte";
  import PodcastView from "./routes/PodcastView.svelte";
  import SeriesView from "./routes/SeriesView.svelte";
  import LiveTvView from "./routes/LiveTvView.svelte";
  import LinkView from "./routes/LinkView.svelte";
  import LibraryView from "./routes/LibraryView.svelte";
  import SearchView from "./routes/SearchView.svelte";
  import Welcome from "./routes/Welcome.svelte";
  import StoryView from "./routes/StoryView.svelte";
  import WrappedView from "./routes/WrappedView.svelte";

  const route = $derived(router.route);
  let splash = $state(true);
</script>

{#if splash}<Splash ondone={() => (splash = false)} />{/if}
{#if !session.current}
  <Welcome />
{:else}
  <Header />
  {#if route.name === "home"}
    <Home />
  {:else if route.name === "library"}
    {#key route.id}<LibraryView id={route.id} folder={route.folder} filter={route.filter} />{/key}
  {:else if route.name === "collection"}
    {#key route.id}<CollectionView id={route.id} filter={route.filter} />{/key}
  {:else if route.name === "item"}
    {#key route.id}<ItemView id={route.id} />{/key}
  {:else if route.name === "series"}
    {#key route.id}<SeriesView id={route.id} />{/key}
  {:else if route.name === "person"}
    {#key route.id}<PersonView id={route.id} />{/key}
  {:else if route.name === "podcasts"}
    <PodcastsView />
  {:else if route.name === "live"}
    <LiveTvView />
  {:else if route.name === "wrapped"}
    <StoryView />
  {:else if route.name === "wrappedDetails"}
    <WrappedView />
  {:else if route.name === "party"}
    {#key route.id}<PartyView id={route.id} />{/key}
  {:else if route.name === "podcast"}
    {#key route.id}<PodcastView id={route.id} />{/key}
  {:else if route.name === "search"}
    <SearchView q={route.q} />
  {:else if route.name === "admin"}
    <AdminView tab={route.tab} user={route.user} />
  {:else if route.name === "account"}
    <AccountView tab={route.tab} />
  {:else if route.name === "link"}
    <LinkView code={route.code} />
  {:else}
    <main class="nf"><h1>Not found</h1></main>
  {/if}
  <MiniPlayer />
  <BookBar />
  <PodcastBar />
{/if}

<style>
  .nf {
    padding: 2rem;
  }
</style>
