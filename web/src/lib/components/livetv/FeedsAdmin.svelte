<script lang="ts">
  import type { LiveFeed, LiveFeedKind } from "../../api/client";
  import { createLiveFeed, deleteLiveFeed, refreshLiveFeeds } from "../../api/livetvEndpoints";
  import "../settings-form.css";

  // Tuners, playlists and guides.
  interface Props {
    feeds: LiveFeed[];
    onchange: () => Promise<void>;
  }
  const { feeds, onchange }: Props = $props();

  const kinds: Record<LiveFeedKind, { label: string; hint: string }> = {
    m3u: { label: "M3U channel list", hint: "A web address, or a file path on the server" },
    xmltv: { label: "XMLTV guide", hint: "A web address, or a file path on the server (.gz is fine)" },
    hdhomerun: { label: "HDHomeRun tuner", hint: "Its IP address, such as 192.168.1.50" },
  };

  let kind = $state<LiveFeedKind>("m3u");
  let name = $state("");
  let url = $state("");
  let tuners = $state(0);
  let error = $state<string | null>(null);

  async function run(action: () => Promise<unknown>): Promise<void> {
    error = null;
    try {
      await action();
      await onchange();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  function add(e: SubmitEvent): void {
    e.preventDefault();
    void run(async () => {
      await createLiveFeed({ kind, name: name.trim() || kinds[kind].label, url, tuners: kind === "m3u" ? tuners : 0 });
      name = url = "";
    });
  }

  function status(f: LiveFeed): string {
    if (f.error) return f.error;
    if (!f.refreshedAt) return "Reading…";
    if (f.kind === "xmltv") return `${f.programs} listings`;
    return `${f.channels} channels${f.tuners ? `, ${f.tuners} at once` : ""}`;
  }
</script>

<h2>Sources</h2>
<ul>
  {#each feeds as f (f.id)}
    <li>
      <div>
        <strong>{f.name}</strong> <span class="muted">{kinds[f.kind].label}</span>
        <div class:error={!!f.error} class="muted">{status(f)}</div>
      </div>
      <button type="button" onclick={() => confirm(`Remove ${f.name} and its channels?`) && run(() => deleteLiveFeed(f.id))}>Remove</button>
    </li>
  {:else}
    <li class="muted">Nothing added yet.</li>
  {/each}
</ul>
{#if feeds.length}<button type="button" onclick={() => run(refreshLiveFeeds)}>Read all again now</button>{/if}

<h3>Add a source</h3>
<form class="settings" onsubmit={add}>
  <label>
    Type
    <select bind:value={kind}>
      {#each Object.entries(kinds) as [value, k] (value)}<option {value}>{k.label}</option>{/each}
    </select>
  </label>
  <label>Name<input bind:value={name} placeholder={kinds[kind].label} /></label>
  <label>Address<input bind:value={url} required placeholder={kinds[kind].hint} /></label>
  {#if kind === "m3u"}
    <label>Streams your provider allows at once (0 for no limit)<input type="number" min="0" bind:value={tuners} /></label>
  {/if}
  {#if error}<p class="error">{error}</p>{/if}
  <button class="primary">Add</button>
</form>

<style>
  ul {
    list-style: none;
    padding: 0;
  }
  li {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--line);
  }
  .muted {
    color: var(--muted);
    font-size: 0.9rem;
  }
  div.error {
    color: var(--error);
  }
</style>
