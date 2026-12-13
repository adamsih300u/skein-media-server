<script lang="ts">
  import type { LetterEntry } from "../api/client";

  interface Props {
    letters: LetterEntry[];
    onjump: (offset: number) => void;
  }
  const { letters, onjump }: Props = $props();
</script>

<!-- A to Z beside a name-ordered grid: each letter jumps to its first title. -->
<nav class="rail" aria-label="Jump to letter">
  {#each letters as l (l.letter)}
    <button type="button" onclick={() => onjump(l.offset)} aria-label={`Jump to ${l.letter}`}>{l.letter}</button>
  {/each}
</nav>

<style>
  .rail {
    position: sticky;
    top: 5rem;
    align-self: flex-start;
    display: flex;
    flex-direction: column;
    max-height: calc(100vh - 6rem);
    overflow-y: auto;
    scrollbar-width: none;
  }
  button {
    background: none;
    border: 0;
    padding: 0.1rem 0.4rem;
    font-size: 0.75rem;
    font-weight: 600;
    line-height: 1.2;
    color: var(--muted);
    cursor: pointer;
  }
  button:hover,
  button:focus-visible {
    color: var(--accent, var(--text));
  }
</style>
