<script lang="ts">
  import type { Wrapped } from "../lib/api/client";
  import { getWrapped } from "../lib/api/wrappedEndpoints";
  import InsightCards from "../lib/components/InsightCards.svelte";
  import RankList from "../lib/components/RankList.svelte";
  import { kindLabel, listened } from "../lib/wrapped";

  let year = $state<number | undefined>(undefined);
  let data = $state<Wrapped | null>(null);
  let error = $state<string | null>(null);

  const message = (e: unknown): string => (e instanceof Error ? e.message : String(e));

  $effect(() => {
    const wanted = year;
    getWrapped(wanted).then(
      (w) => {
        data = w;
        error = null;
      },
      (e: unknown) => (error = message(e)),
    );
  });

  // The page always offers the current year, even before its first play.
  const years = $derived(data ? [...new Set([new Date().getFullYear(), ...data.years])].sort((a, b) => b - a) : []);
  const busiest = $derived(data?.busiestDay);
  const dayName = (iso: string): string => new Date(`${iso}T00:00:00`).toLocaleDateString(undefined, { month: "long", day: "numeric" });
</script>

<main>
  {#if error}
    <p class="error">{error}</p>
  {:else if data}
    <header>
      <h1>Your {data.year} Wrapped</h1>
      <select value={data.year} onchange={(e) => (year = Number(e.currentTarget.value))} aria-label="Year">
        {#each years as y (y)}<option value={y}>{y}</option>{/each}
      </select>
    </header>

    {#if data.plays === 0}
      <p class="muted">Nothing played in {data.year} yet. Plays are counted from the day Skein started keeping history.</p>
    {:else}
      <section class="big">
        <strong>{listened(data.minutes)}</strong>
        <span>across {data.plays} plays on {data.activeDays} {data.activeDays === 1 ? "day" : "days"}</span>
      </section>
      <ul class="stats">
        <li><strong>{data.longestStreak}</strong><span>{data.longestStreak === 1 ? "day" : "days"} in a row, your longest streak</span></li>
        {#if busiest}<li><strong>{dayName(busiest.date)}</strong><span>your busiest day, {busiest.plays} plays</span></li>{/if}
        {#each data.kinds as k (k.kind)}
          <li><strong>{k.plays}</strong><span>{kindLabel(k.kind).toLowerCase()}, {k.items} different, {listened(k.minutes)}</span></li>
        {/each}
      </ul>
      <InsightCards insights={data.insights} />
      <RankList title="Top songs" entries={data.tracks} />
      <RankList title="Top artists" entries={data.artists} />
      <RankList title="Top albums" entries={data.albums} />
      {#if data.genres.length > 0}
        <section>
          <h2>Top genres</h2>
          <p>{data.genres.map((g) => g.name).join(" · ")}</p>
        </section>
      {/if}
      <RankList title="Most watched" entries={data.screen} shape="tall" />
      <RankList title="Books finished" entries={data.books} shape="tall" />
    {/if}
  {/if}
</main>

<style>
  main {
    padding: 1.5rem 2rem 6rem;
    max-width: 44rem;
  }
  header {
    display: flex;
    align-items: baseline;
    gap: 1rem;
  }
  h1 {
    margin: 0;
    font-size: 1.6rem;
  }
  .big {
    display: grid;
    margin: 1.5rem 0;
  }
  .big strong {
    font-size: 2.6rem;
    line-height: 1.1;
  }
  .stats {
    list-style: none;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(13rem, 1fr));
    gap: 0.8rem;
  }
  .stats li {
    display: grid;
    padding: 0.8rem 1rem;
    border: 1px solid var(--line);
    border-radius: 0.6rem;
  }
  .stats strong {
    font-size: 1.4rem;
  }
  .stats span {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
