<script lang="ts">
  import type { Item } from "../api/client";
  import { music } from "../music/engine.svelte";
  import { clock } from "../format";
  import { trackEntry } from "../music/entries";
  import type { QueueEntry } from "../music/queue";
  import TrackMenu from "./TrackMenu.svelte";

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

  let note = $state("");
  let clear: ReturnType<typeof setTimeout> | undefined;
  let menus: (TrackMenu | undefined)[] = [];

  function announce(text: string): void {
    note = text;
    clearTimeout(clear);
    clear = setTimeout(() => (note = ""), 3000);
  }

  function rightClick(e: MouseEvent, i: number): void {
    e.preventDefault();
    menus[i]?.openAt(e.clientX, e.clientY);
  }

  const entries = $derived(tracks.map((t) => trackEntry(t, lines ? lines(t) : line, art)));
  const multiDisc = $derived(tracks.some((t) => (t.parentIndexNumber ?? 1) > 1));
  const playing = (id: string): boolean => music.entry?.id === id && !music.paused;
  const num = (t: Item, i: number): string =>
    t.indexNumber === undefined ? String(i + 1) : multiDisc ? `${t.parentIndexNumber ?? 1}.${t.indexNumber}` : String(t.indexNumber);
</script>

<ol>
  {#each tracks as t, i (t.id)}
    <li class:now={music.entry?.id === t.id} oncontextmenu={(e) => rightClick(e, i)}>
      <button class="row" onclick={() => music.play(entries, i)}>
        <span class="n">{playing(t.id) ? "♪" : num(t, i)}</span>
        <span class="t">{t.name}</span>
        <span class="d">{clock(t.durationMs ?? 0)}</span>
      </button>
      <TrackMenu bind:this={menus[i]} trackId={t.id} entry={entries[i]} onremove={onremove ? () => onremove(i) : undefined} onnote={announce} />
    </li>
  {/each}
</ol>
<p class="note" role="status">{note}</p>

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
  li:hover :global(.more),
  li:focus-within :global(.more) {
    opacity: 1;
  }
  .note {
    min-height: 1.2rem;
    margin: 0.5rem 0 0;
    color: var(--muted);
    font-size: 0.85rem;
  }
</style>
