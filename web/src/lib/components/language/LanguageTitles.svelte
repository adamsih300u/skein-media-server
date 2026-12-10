<script lang="ts">
  import type { LanguageTitle } from "../../api/client";
  import { changeLanguageTitle, removeLanguageTitle } from "../../api/languageEndpoints";
  import LanguageReview from "./LanguageReview.svelte";

  interface Props {
    titles: LanguageTitle[];
    paused: boolean;
    onpause: (paused: boolean) => void;
    onchange: () => void;
  }
  const { titles, paused, onpause, onchange }: Props = $props();

  let reviewing = $state<string | null>(null);
  let error = $state<string | null>(null);

  const labels: Record<LanguageTitle["state"], string> = {
    queued: "Waiting",
    running: "Analyzing",
    done: "Ready",
    failed: "Failed",
  };
  // The first rows only, so a library of episodes stays quick to draw.
  const shown = 200;

  async function run(task: () => Promise<unknown>): Promise<void> {
    error = null;
    try {
      await task();
      onchange();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

{#if titles.length === 0}
  <p class="muted">No titles yet. Choose <strong>Filter language</strong> on a movie, episode, season or series.</p>
{:else}
  <p>
    <button onclick={() => onpause(!paused)}>{paused ? "Resume" : "Pause"}</button>
    {#if paused}<span class="muted">Paused. No new title starts.</span>{/if}
  </p>
  {#if error}<p class="error">{error}</p>{/if}
  <ul>
    {#each titles.slice(0, shown) as t (t.itemId)}
      <li>
        <div class="row">
          <span class="name">{t.name}</span>
          <span class="muted">{labels[t.state]}{t.state === "running" ? ` ${t.progress}%` : ""}{t.state === "running" && t.node ? ` on ${t.node}` : ""}</span>
          {#if t.state === "queued"}<button onclick={() => run(() => changeLanguageTitle(t.itemId, "first"))}>Move to top</button>{/if}
          {#if t.state === "done"}
            <button onclick={() => (reviewing = reviewing === t.itemId ? null : t.itemId)}>{reviewing === t.itemId ? "Close" : "Review"}</button>
            <button onclick={() => run(() => changeLanguageTitle(t.itemId, "again"))}>Analyze again</button>
          {/if}
          {#if t.state === "failed"}<button onclick={() => run(() => changeLanguageTitle(t.itemId, "again"))}>Retry</button>{/if}
          <button onclick={() => run(() => removeLanguageTitle(t.itemId))}>{t.state === "queued" || t.state === "running" ? "Cancel" : "Remove"}</button>
        </div>
        {#if t.state === "failed"}<p class="error">{t.error}</p>{/if}
        {#if t.noSubtitles && t.state !== "failed"}
          <p class="warn">No text subtitles. More words can slip through. To catch more, add an English subtitle file beside the video.</p>
        {/if}
        {#if reviewing === t.itemId && t.state === "done"}<LanguageReview id={t.itemId} />{/if}
      </li>
    {/each}
  </ul>
  {#if titles.length > shown}<p class="muted">{titles.length - shown} more not shown.</p>{/if}
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  li {
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--line);
  }
  .row {
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  .name {
    flex: 1;
    min-width: 12rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.9rem;
  }
  .error,
  .warn {
    color: var(--error);
  }
</style>
