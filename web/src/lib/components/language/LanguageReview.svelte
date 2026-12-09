<script lang="ts">
  import type { LanguageAnalysis, LanguageMuteChange } from "../../api/client";
  import { getLanguageMutes, setLanguageMute, setSubtitleDelay } from "../../api/languageEndpoints";
  import { clock } from "../../format";

  // One title's mutes, and its subtitle lines for muting what slipped through.
  const { id }: { id: string } = $props();

  let data = $state<LanguageAnalysis | null>(null);
  let find = $state("");
  let error = $state<string | null>(null);
  let delay = $state("0");

  async function load(): Promise<void> {
    try {
      data = await getLanguageMutes(id);
      delay = String(data.subtitleDelayMs / 1000);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
  $effect(() => {
    void load();
  });

  async function change(body: LanguageMuteChange): Promise<void> {
    error = null;
    try {
      await setLanguageMute(id, body);
      await load();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function saveDelay(): Promise<void> {
    error = null;
    const seconds = Number(delay);
    if (!Number.isFinite(seconds) || Math.abs(seconds) > 60) {
      error = "Enter a delay between -60 and 60 seconds.";
      return;
    }
    try {
      await setSubtitleDelay(id, Math.round(seconds * 1000));
      await load();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  // Matches words, or a time as the player shows it, such as 1:19.
  const found = $derived.by(() => {
    const q = find.trim().toLowerCase();
    if (!q || !data) return [];
    return data.lines.filter((l) => l.text.toLowerCase().includes(q) || clock(l.startMs).startsWith(q)).slice(0, 30);
  });
</script>

{#if error}<p class="error">{error}</p>{/if}
{#if data}
  <label>
    Subtitle delay (seconds)
    <span class="row">
      <input type="number" step="0.1" min="-60" max="60" bind:value={delay} />
      <button onclick={saveDelay}>Save</button>
    </span>
  </label>
  <p class="muted">Positive shows subtitles later. Set it before you review mutes.</p>
  <p class="muted">{data.mutes.filter((m) => !m.unmuted).length} mutes</p>
  <ul class="mutes">
    {#each data.mutes as m (`${m.startMs}-${m.wholeLine}`)}
      <li class:off={m.unmuted}>
        <span class="time">{clock(m.startMs)}</span>
        <span class="text">
          {#if m.word}<strong>{m.word}</strong>{/if}
          {m.line}
          <span class="muted">{m.manual ? "· muted by you" : m.wholeLine ? "· whole line" : m.review ? "· check this" : ""}</span>
        </span>
        <button onclick={() => change({ startMs: m.startMs, muted: m.unmuted, line: m.manual })}>{m.unmuted ? "Restore" : "Unmute"}</button>
      </li>
    {/each}
  </ul>
  {#if data.lines.length > 0}
    <label>
      Mute another line
      <input bind:value={find} placeholder="Words or a time, such as 1:19" />
    </label>
    <ul>
      {#each found as l (l.startMs)}
        <li>
          <span class="time">{clock(l.startMs)}</span>
          <span class="text">{l.text}</span>
          <button onclick={() => change({ startMs: l.startMs, muted: true, line: true })}>Mute line</button>
        </li>
      {/each}
    </ul>
  {:else}
    <p class="muted">To mute a line yourself, add an English subtitle file beside the video.</p>
  {/if}
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
  }
  .mutes {
    max-height: 24rem;
    overflow-y: auto;
  }
  li {
    display: flex;
    gap: 0.75rem;
    align-items: baseline;
    padding: 0.25rem 0;
  }
  .off .text {
    opacity: 0.5;
  }
  .time {
    min-width: 4rem;
    font-variant-numeric: tabular-nums;
  }
  .text {
    flex: 1;
  }
  label {
    display: grid;
    gap: 0.35rem;
    max-width: 24rem;
  }
  .row {
    display: flex;
    gap: 0.5rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
