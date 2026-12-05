<script lang="ts">
  import type { ItemDetail } from "../api/client";
  import { clock, duration, episodeCode, resolution } from "../format";
  import { imageUrl } from "../images";
  import RecommendDialog from "./RecommendDialog.svelte";
  import UserDataButtons from "./UserDataButtons.svelte";

  // The top of an item page: artwork on the left; title, facts and actions
  // together on the right, so Play sits next to what it plays.
  interface Props {
    item: ItemDetail;
    onplay: (fromStart: boolean) => void;
  }
  const { item, onplay }: Props = $props();

  const book = $derived(item.kind === "book");
  const playable = $derived(item.kind === "movie" || item.kind === "episode" || book);
  // Authors and books have favorites, but "watched" means nothing for them.
  const watchable = $derived(item.kind !== "author" && !book);
  const episode = $derived(item.kind === "episode");
  // Album and artist art is square, and smaller so the tracks start higher.
  const music = $derived(item.kind === "artist" || item.kind === "album" || item.kind === "track");
  const logo = $derived(imageUrl(item, "logo", 800));
  const art = $derived(imageUrl(item, "primary", 400));
  const resumeMs = $derived(item.userData?.positionMs ?? 0);
  const facts = $derived(
    [
      episode ? episodeCode(item) : item.year ? String(item.year) : "",
      duration(item.durationMs),
      resolution(item.width, item.height),
      item.metadata?.contentRating ?? "",
      item.metadata?.rating ? `★ ${item.metadata.rating.toFixed(1)}` : "",
    ].filter(Boolean),
  );
</script>

<header>
  {#if art}<img class:still={episode} class:square={music} class="art" src={art} alt="" />{/if}
  <div class="info">
    <h1>
      {#if logo}<img class="logo" src={logo} alt={item.name} />{:else}{item.name}{/if}
    </h1>
    {#if episode && logo}<p class="title">{item.name}</p>{/if}
    {#if facts.length}<p class="facts">{facts.join("  ·  ")}</p>{/if}
    <div class="actions">
      {#if playable}
        <button class="primary" onclick={() => onplay(false)}>
          {resumeMs > 0 ? `Resume from ${clock(resumeMs)}` : "Play"}
        </button>
        {#if resumeMs > 0}<button onclick={() => onplay(true)}>Start over</button>{/if}
      {/if}
      <UserDataButtons itemId={item.id} data={item.userData} folder={!playable && watchable} icons={playable} {watchable} />
      <RecommendDialog itemId={item.id} />
    </div>
  </div>
</header>

<style>
  header {
    display: flex;
    gap: 2rem;
    align-items: center;
    margin-bottom: 1.5rem;
  }
  .art {
    width: 14rem;
    aspect-ratio: 2 / 3;
    object-fit: cover;
    border-radius: 0.5rem;
    box-shadow: 0 8px 28px #000a;
    flex: none;
  }
  .still {
    width: 24rem;
    aspect-ratio: 16 / 9;
  }
  .square {
    width: 10rem;
    aspect-ratio: 1;
  }
  .info {
    min-width: 0;
  }
  h1 {
    margin: 0 0 0.5rem;
  }
  .logo {
    max-width: min(30rem, 100%);
    max-height: 8rem;
    display: block;
  }
  .title {
    margin: 0 0 0.25rem;
    font-size: 1.1rem;
  }
  .facts {
    color: var(--muted);
    margin: 0 0 1.25rem;
  }
  .actions {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  @media (max-width: 40rem) {
    header {
      flex-direction: column;
      align-items: flex-start;
    }
    .art,
    .still {
      width: min(14rem, 70vw);
    }
    .still {
      width: 100%;
    }
  }
</style>
