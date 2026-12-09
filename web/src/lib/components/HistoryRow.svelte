<script lang="ts">
  import type { WatchEntry } from "../api/client";
  import { clock } from "../format";
  import { timeOfDay } from "../when";

  interface Props {
    entry: WatchEntry;
  }
  const { entry }: Props = $props();

  // An admin who hides a library from themselves gets no picture of it.
  let noArt = $state(false);
  const art = $derived(entry.artItemId ? `/api/v1/items/${entry.artItemId}/images/primary?maxWidth=120` : undefined);
  const partway = $derived(!entry.finished && entry.positionMs > 0);
  const done = $derived(entry.durationMs > 0 ? Math.min((entry.positionMs / entry.durationMs) * 100, 100) : 0);
</script>

<li>
  {#if art && !noArt}<img src={art} alt="" loading="lazy" onerror={() => (noArt = true)} />{:else}<div class="img"></div>{/if}
  <div class="what">
    <strong>{entry.title}</strong>
    <span class="muted">{entry.subtitle}</span>
  </div>
  <div class="when">
    <span>{timeOfDay(entry.at)}</span>
    {#if entry.finished}
      <span class="muted">Finished</span>
    {:else if partway}
      <span class="muted">Stopped at {clock(entry.positionMs)}</span>
      {#if done > 0}<span class="rail"><i style:width="{done}%"></i></span>{/if}
    {/if}
  </div>
</li>

<style>
  li {
    display: flex;
    gap: 0.75rem;
    align-items: center;
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--line);
  }
  img,
  .img {
    flex: none;
    width: 2.75rem;
    height: 4rem;
    object-fit: contain;
    border-radius: 0.25rem;
    background: var(--panel);
  }
  .what {
    flex: 1;
    min-width: 0;
    display: grid;
    gap: 0.15rem;
  }
  .when {
    flex: none;
    display: grid;
    gap: 0.2rem;
    justify-items: end;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .rail {
    width: 7rem;
    height: 4px;
    border-radius: 2px;
    background: #fff2;
  }
  .rail i {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--accent);
  }
</style>
