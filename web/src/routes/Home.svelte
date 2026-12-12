<script lang="ts">
  import { home } from "../lib/home.svelte";
  import Row from "../lib/components/Row.svelte";
  import LibraryChip from "../lib/components/LibraryChip.svelte";
  import LibraryTile from "../lib/components/LibraryTile.svelte";
  import LiveTvTile from "../lib/components/livetv/LiveTvTile.svelte";
  import { liveTvAccess } from "../lib/livetv/access.svelte";
  import WrappedBanner from "../lib/components/WrappedBanner.svelte";
  import { href } from "../lib/router.svelte";
  import { session } from "../lib/session.svelte";
  import { userLook } from "../lib/userLook.svelte";

  const refresh = (): Promise<void> => home.refresh();
  const recommendedItems = $derived(home.recommended.map((r) => r.item));
  const captions = $derived(new Map(home.recommended.map((r) => [r.item.id, r.caption])));
  const invites = $derived(
    new Map(home.recommended.flatMap((r) => (r.partyId ? [[r.item.id, href(`/party/${r.partyId}`)] as const] : []))),
  );
  const resumingCaptions = $derived(new Map(Object.entries(home.resumingCaptions)));
  const resumingCards = $derived(new Map(Object.entries(home.resumingCards)));

  // Poll while any library is scanning so new items appear on their own.
  const scanning = $derived(home.libraries.some((l) => l.scan?.state === "queued" || l.scan?.state === "running"));
  $effect(() => {
    void refresh();
    void liveTvAccess.refresh();
  });
  $effect(() => {
    if (!scanning) return;
    const t = setInterval(() => void refresh(), 2000);
    return () => clearInterval(t);
  });
</script>

<main>
  {#if home.loaded && home.libraries.length === 0 && !liveTvAccess.enabled}
    <section class="empty">
      <h2>No libraries yet</h2>
      {#if session.user?.isAdmin}
        <p>Point Skein at your movies and shows to get started.</p>
        <a class="button primary" href={href("/admin")}>Add a library</a>
      {:else}
        <p>Ask an admin to add a library.</p>
      {/if}
    </section>
  {:else}
    <nav class="libraries" class:chips={userLook.chooser === "chips"}>
      {#each home.libraries as lib (lib.id)}
        {#if userLook.chooser === "chips"}
          <LibraryChip {lib} />
        {:else}
          <LibraryTile {lib} admin={session.user?.isAdmin === true} onchange={() => void refresh()} />
        {/if}
      {/each}
      {#if liveTvAccess.enabled}<LiveTvTile channels={liveTvAccess.channels} />{/if}
    </nav>
    <WrappedBanner />
    <Row
      title="Continue watching"
      items={home.resuming}
      captions={resumingCaptions}
      cards={resumingCards}
      codeInCaption
      ondismiss={(id) => void home.dismissResuming(id)}
      dismissLabel="Remove from Continue watching"
    />
    <Row
      title="Recommended for you"
      items={recommendedItems}
      {captions}
      links={invites}
      ondismiss={(id) => void home.dismiss(id)}
      dismissLabel="Not interested"
    />
    {#if userLook.recentlyAddedAll}
      <Row title="Recently added movies" items={home.recentMovies} />
      <Row title="New episodes" items={home.recentEpisodes} />
    {/if}
    {#each home.libraryRows as row (row.id)}<Row title={row.title} items={row.items} />{/each}
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem;
  }
  .libraries {
    display: flex;
    gap: 1rem;
    flex-wrap: wrap;
    margin-bottom: 2rem;
  }
  .libraries.chips {
    gap: 0.5rem;
  }
  .empty {
    max-width: 30rem;
    margin: 10vh auto;
    text-align: center;
  }
</style>
