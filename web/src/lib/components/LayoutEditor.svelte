<script lang="ts">
  import type { LibraryLayout } from "../api/client";
  import { move } from "../layout";

  interface Props {
    entries: LibraryLayout[];
    onchange: (next: LibraryLayout[]) => void;
  }
  const { entries, onchange }: Props = $props();

  function patch(i: number, change: Partial<LibraryLayout>): void {
    onchange(entries.map((e, n) => (n === i ? { ...e, ...change } : e)));
  }
</script>

<ul>
  {#each entries as e, i (e.libraryId)}
    <li>
      <span class="name">{e.name ?? e.libraryId}</span>
      <label><input type="checkbox" checked={!e.hidden} onchange={(ev) => patch(i, { hidden: !ev.currentTarget.checked })} /> Show</label>
      {#if e.noHomeRow}
        <span></span>
      {:else}
        <label><input type="checkbox" checked={e.homeRow} onchange={(ev) => patch(i, { homeRow: ev.currentTarget.checked })} /> Recently added row</label>
      {/if}
      <button type="button" aria-label="Move {e.name} up" disabled={i === 0} onclick={() => onchange(move(entries, i, -1))}>Up</button>
      <button type="button" aria-label="Move {e.name} down" disabled={i === entries.length - 1} onclick={() => onchange(move(entries, i, 1))}>Down</button>
    </li>
  {/each}
</ul>

<style>
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 0.5rem;
  }
  li {
    display: grid;
    grid-template-columns: 1fr auto auto auto auto;
    gap: 0.75rem;
    align-items: center;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--line);
    border-radius: 0.4rem;
    background: var(--panel);
  }
  label {
    display: flex;
    gap: 0.35rem;
    align-items: center;
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>
