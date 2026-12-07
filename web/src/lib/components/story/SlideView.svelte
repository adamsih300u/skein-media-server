<script lang="ts">
  import type { WrappedEntry } from "../../api/client";
  import { href } from "../../router.svelte";
  import { saveCard } from "../../story/card";
  import type { SlideSpec } from "../../story/slides";
  import { artUrl, kindLabel, listened } from "../../wrapped";
  import CountUp from "./CountUp.svelte";

  interface Props {
    spec: SlideSpec;
  }
  const { spec }: Props = $props();

  const HUE: Record<SlideSpec["kind"], number> = {
    intro: 265, total: 330, streak: 20, artist: 150, tracks: 200, genres: 290, screen: 8, books: 40, insight: 175, summary: 265,
  };
  const day = (iso: string): string => new Date(`${iso}T00:00:00`).toLocaleDateString(undefined, { month: "long", day: "numeric" });
  let saveError = $state<string | null>(null);
  const save = (s: Extract<SlideSpec, { kind: "summary" }>): void => {
    saveError = null;
    saveCard(s).catch((e: unknown) => (saveError = e instanceof Error ? e.message : String(e)));
  };
  const hide = (e: Event): void => void ((e.currentTarget as HTMLImageElement).style.visibility = "hidden");
</script>

{#snippet picks(entries: WrappedEntry[], tall: boolean)}
  <ol>
    {#each entries as e, i (e.id)}
      <li style:--i={i}>
        <span class="rank">{i + 1}</span>
        <img class:tall src={artUrl(e.artId, 160)} alt="" onerror={hide} />
        <span class="name"><strong>{e.name}</strong>{#if e.detail && e.detail !== "movie" && e.detail !== "series"}<small>{e.detail}</small>{/if}</span>
      </li>
    {/each}
  </ol>
{/snippet}

<section class="slide" style:--hue={HUE[spec.kind]}>
  {#if spec.kind === "intro"}
    <p class="kicker">Skein</p>
    <h1 class="huge">Your {spec.year}<br />Wrapped</h1>
    <p class="sub">Let's look back.</p>
  {:else if spec.kind === "total"}
    {@const hours = Math.floor(spec.minutes / 60)}
    <p class="kicker">This year you spent</p>
    <h1 class="huge">{#if hours > 0}<CountUp value={hours} /> <small>hours</small>{:else}<CountUp value={spec.minutes} /> <small>minutes</small>{/if}</h1>
    <p class="sub">listening and watching, across {spec.plays.toLocaleString()} plays on {spec.activeDays} {spec.activeDays === 1 ? "day" : "days"}.</p>
  {:else if spec.kind === "streak"}
    <p class="kicker">Your longest streak</p>
    <h1 class="huge"><CountUp value={spec.days} /> <small>{spec.days === 1 ? "day" : "days"} in a row</small></h1>
    {#if spec.busiest}<p class="sub">Your busiest day was {day(spec.busiest.date)}, with {spec.busiest.plays} plays.</p>{/if}
  {:else if spec.kind === "artist"}
    <p class="kicker">Your top artist</p>
    <img class="hero" src={artUrl(spec.entry.artId, 480)} alt="" onerror={hide} />
    <h1 class="big">{spec.entry.name}</h1>
    <p class="sub">{spec.entry.plays} plays</p>
  {:else if spec.kind === "tracks"}
    <p class="kicker">Your top songs</p>
    {@render picks(spec.entries, false)}
  {:else if spec.kind === "genres"}
    <p class="kicker">Your sound</p>
    <ol class="genres">
      {#each spec.genres as g, i (g.name)}
        <li style:--i={i}><strong>{g.name}</strong><small>{g.plays} plays</small></li>
      {/each}
    </ol>
  {:else if spec.kind === "screen"}
    <p class="kicker">On screen</p>
    {@render picks(spec.entries, true)}
  {:else if spec.kind === "books"}
    <p class="kicker">{kindLabel("book")}</p>
    {@render picks(spec.entries, true)}
  {:else if spec.kind === "insight"}
    {@const i = spec.insight}
    <p class="kicker">{i.title}</p>
    {#if i.artId}<img class="hero" src={artUrl(i.artId, 480)} alt="" onerror={hide} />{/if}
    <h1 class={i.headline.length > 4 ? "big" : "huge"}>{i.headline}</h1>
    <p class="sub">{i.detail}</p>
  {:else}
    <p class="kicker">Your {spec.year} in short</p>
    <h1 class="big">{listened(spec.minutes)}</h1>
    <ul class="recap">
      {#if spec.artist}<li><small>Top artist</small><strong>{spec.artist}</strong></li>{/if}
      {#if spec.track}<li><small>Top song</small><strong>{spec.track}</strong></li>{/if}
      {#if spec.genre}<li><small>Top genre</small><strong>{spec.genre}</strong></li>{/if}
    </ul>
    <div class="actions">
      <button class="cta" onclick={() => save(spec)}>Save as image</button>
      <a class="cta plain" href={href("/wrapped/details")}>See the full details</a>
    </div>
    {#if saveError}<p class="sub">{saveError}</p>{/if}
  {/if}
</section>

<style>
  .slide {
    height: 100%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 1rem;
    padding: 5rem clamp(1.5rem, 8vw, 6rem) 3rem;
    background: linear-gradient(160deg, hsl(var(--hue) 70% 30%), hsl(calc(var(--hue) + 40) 60% 10%));
  }
  .kicker {
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.12em;
    font-size: 0.85rem;
    opacity: 0.8;
  }
  .huge {
    margin: 0;
    font-size: clamp(3rem, 12vw, 8rem);
    line-height: 1;
  }
  .huge small {
    font-size: 0.35em;
    font-weight: 500;
  }
  .big {
    margin: 0;
    font-size: clamp(2rem, 7vw, 4.5rem);
    line-height: 1.05;
  }
  .sub {
    margin: 0;
    font-size: clamp(1rem, 2.4vw, 1.5rem);
    opacity: 0.85;
  }
  .hero {
    width: min(55vw, 17rem);
    aspect-ratio: 1;
    object-fit: cover;
    border-radius: 0.8rem;
    background: rgb(255 255 255 / 0.12);
    box-shadow: 0 1rem 3rem rgb(0 0 0 / 0.45);
  }
  ol {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 0.8rem;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    font-size: clamp(1.1rem, 3vw, 1.8rem);
  }
  .rank {
    width: 2rem;
    font-weight: 800;
    opacity: 0.7;
  }
  img:not(.hero) {
    width: 3.6rem;
    height: 3.6rem;
    object-fit: cover;
    border-radius: 0.4rem;
    background: rgb(255 255 255 / 0.12);
  }
  img.tall {
    width: 2.6rem;
    height: 3.8rem;
  }
  .name {
    display: grid;
    min-width: 0;
  }
  .name small,
  li small {
    font-size: 0.6em;
    opacity: 0.75;
  }
  .genres li {
    display: grid;
    gap: 0;
    font-size: clamp(1.6rem, 6vw, 3.4rem);
    font-weight: 800;
  }
  .recap {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 0.6rem;
  }
  .recap li {
    display: grid;
    gap: 0;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.7rem;
    margin-top: 0.5rem;
  }
  .cta {
    pointer-events: auto;
    padding: 0.7rem 1.2rem;
    border: 1px solid #fff;
    border-radius: 2rem;
    font: inherit;
    font-weight: 700;
    color: #000;
    background: #fff;
    cursor: pointer;
  }
  .cta.plain {
    color: #fff;
    background: none;
  }
  @media (prefers-reduced-motion: no-preference) {
    .slide > :global(*) {
      animation: rise 0.6s both;
    }
    li {
      animation: rise 0.6s both;
      animation-delay: calc(var(--i, 0) * 0.18s + 0.2s);
    }
    @keyframes rise {
      from {
        opacity: 0;
        transform: translateY(1.2rem);
      }
    }
  }
</style>
