<script lang="ts">
  import { music } from "../music/engine.svelte";
  import { clock } from "../music/entries";

  // The play queue: what is playing, what comes next. Click a row to jump to
  // it; the arrows reorder, the cross removes.
  interface Props {
    onclose: () => void;
  }
  const { onclose }: Props = $props();

  const left = $derived(music.queue.slice(music.index + 1).reduce((n, e) => n + (e.durationMs ?? 0), 0) / 1000);
</script>

<section class="panel" aria-label="Play queue">
  <header>
    <h2>Queue <small>{music.queue.length} · {clock(left)} left</small></h2>
    <button class="link" disabled={music.index >= music.queue.length - 1} onclick={() => music.clearUpcoming()}>Clear upcoming</button>
    <button class="link" onclick={onclose} aria-label="Close queue">✕</button>
  </header>
  <ol>
    {#each music.queue as e, i (e.key)}
      <li class:now={i === music.index} class:past={i < music.index}>
        <button class="row" onclick={() => music.jump(i)}>
          <span class="n">{i === music.index ? (music.paused ? "❚❚" : "♪") : i + 1}</span>
          <span class="t"><strong>{e.title}</strong><small>{e.line}</small></span>
          <span class="d">{e.kind === "station" ? "LIVE" : clock((e.durationMs ?? 0) / 1000)}</span>
        </button>
        <button class="link" aria-label="Move up" disabled={i === 0} onclick={() => music.move(i, i - 1)}>↑</button>
        <button class="link" aria-label="Move down" disabled={i === music.queue.length - 1} onclick={() => music.move(i, i + 1)}>↓</button>
        <button class="link" aria-label="Remove from queue" onclick={() => music.remove(i)}>✕</button>
      </li>
    {:else}
      <li class="empty">Nothing queued.</li>
    {/each}
  </ol>
</section>

<style>
  .panel {
    position: fixed;
    right: 0;
    bottom: var(--player-h, 4.5rem);
    z-index: 29;
    width: min(28rem, 100vw);
    max-height: min(60vh, 32rem);
    display: flex;
    flex-direction: column;
    background: var(--panel);
    border: 1px solid #ffffff14;
    border-radius: 0.6rem 0 0 0;
    box-shadow: 0 -8px 24px #0006;
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    border-bottom: 1px solid #ffffff14;
  }
  h2 {
    flex: 1;
    margin: 0;
    font-size: 1rem;
  }
  small {
    color: var(--muted);
    font-weight: 400;
  }
  ol {
    list-style: none;
    margin: 0;
    padding: 0.25rem;
    overflow-y: auto;
  }
  li {
    display: flex;
    align-items: center;
    border-radius: 0.3rem;
  }
  li:hover {
    background: #ffffff0d;
  }
  li.past {
    opacity: 0.55;
  }
  li.now .t strong {
    color: var(--accent);
  }
  .row {
    flex: 1;
    min-width: 0;
    display: flex;
    gap: 0.6rem;
    align-items: center;
    text-align: left;
    background: none;
    padding: 0.4rem;
  }
  .n {
    width: 1.8rem;
    text-align: right;
    color: var(--muted);
  }
  .t {
    flex: 1;
    min-width: 0;
    display: grid;
  }
  .t strong,
  .t small {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .d {
    color: var(--muted);
    font-size: 0.8rem;
  }
  .link:disabled {
    opacity: 0.3;
  }
  .empty {
    padding: 1rem;
    color: var(--muted);
  }
</style>
