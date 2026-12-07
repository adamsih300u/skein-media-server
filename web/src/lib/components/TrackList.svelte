<script lang="ts">
  import type { Item } from "../api/client";
  import { music } from "../music/engine.svelte";
  import { clock } from "../format";
  import { trackEntry } from "../music/entries";
  import type { QueueEntry } from "../music/queue";
  import AddToPlaylist from "./AddToPlaylist.svelte";

  interface Props {
    tracks: Item[];
    /** Artist and album, shown under the player's title. */
    line: string;
    art?: QueueEntry["art"];
    /** Shown instead of a track number, e.g. for a playlist. */
    lines?: (item: Item) => string;
    /** Shows a remove button on each row, e.g. for an editable playlist. */
    onremove?: ((index: number) => void) | undefined;
  }
  const { tracks, line, art, lines, onremove }: Props = $props();

  const entries = $derived(tracks.map((t) => trackEntry(t, lines ? lines(t) : line, art)));
  const multiDisc = $derived(tracks.some((t) => (t.parentIndexNumber ?? 1) > 1));
  const playing = (id: string): boolean => music.entry?.id === id && !music.paused;
  const num = (t: Item, i: number): string =>
    t.indexNumber === undefined ? String(i + 1) : multiDisc ? `${t.parentIndexNumber ?? 1}.${t.indexNumber}` : String(t.indexNumber);
</script>

<ol>
  {#each tracks as t, i (t.id)}
    <li class:now={music.entry?.id === t.id}>
      <button class="row" onclick={() => music.play(entries, i)}>
        <span class="n">{playing(t.id) ? "♪" : num(t, i)}</span>
        <span class="t">{t.name}</span>
        <span class="d">{clock(t.durationMs ?? 0)}</span>
      </button>
      <button class="link q" title="Play next" aria-label="Play next" onclick={() => entries[i] && music.playNext([entries[i]])}>⤵</button>
      <button class="link q" title="Add to end of queue" aria-label="Add to queue" onclick={() => entries[i] && music.enqueue([entries[i]])}>＋</button>
      <AddToPlaylist itemIds={[t.id]} />
      {#if onremove}<button class="link q" aria-label="Remove from playlist" onclick={() => onremove(i)}>✕</button>{/if}
    </li>
  {/each}
</ol>

<style>
  ol {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    border-radius: 0.3rem;
  }
  li:hover,
  li.now {
    background: var(--panel);
  }
  .row {
    flex: 1;
    display: flex;
    gap: 0.75rem;
    text-align: left;
    background: none;
    padding: 0.5rem 0.5rem;
  }
  .n {
    width: 2.5rem;
    color: var(--muted);
    text-align: right;
  }
  .t {
    flex: 1;
  }
  .d {
    color: var(--muted);
  }
  .now .t {
    color: var(--accent);
  }
  .q {
    color: var(--muted);
  }
</style>
