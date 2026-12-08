<script lang="ts">
  import type { LiveChannelPatch, LiveLineup } from "../../api/client";
  import { updateLiveChannel } from "../../api/livetvEndpoints";

  // Which channels show, and which guide listing each one follows.
  interface Props {
    lineup: LiveLineup;
    onchange: () => Promise<void>;
  }
  const { lineup, onchange }: Props = $props();

  const AUTO = "auto";
  const PAGE = 100;
  let filter = $state("");
  let error = $state<string | null>(null);
  /** The row whose listing menu holds every guide channel. */
  let open = $state("");

  const matches = $derived(
    lineup.channels.filter((c) => `${c.number} ${c.name} ${c.feedName}`.toLowerCase().includes(filter.toLowerCase())),
  );
  const names = $derived(new Map(lineup.guideChannels.map((g) => [g.id, g.name])));

  async function patch(id: string, body: LiveChannelPatch): Promise<void> {
    error = null;
    try {
      await updateLiveChannel(id, body);
      await onchange();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<h2>Channels</h2>
<input type="search" bind:value={filter} placeholder="Find a channel" aria-label="Find a channel" />
{#if error}<p class="error">{error}</p>{/if}
<table>
  <thead><tr><th>Show</th><th>Channel</th><th>Guide listing</th></tr></thead>
  <tbody>
    {#each matches.slice(0, PAGE) as c (c.id)}
      <tr>
        <td><input type="checkbox" checked={!c.hidden} aria-label={`Show ${c.name}`} onchange={(e) => patch(c.id, { hidden: !e.currentTarget.checked })} /></td>
        <td>{c.number} {c.name}<div class="muted">{c.feedName}</div></td>
        <td>
          <!-- Only this row's choice is listed until opened: guides can hold thousands. -->
          <select
            value={c.guideFixed ? (c.guideId ?? "") : AUTO}
            aria-label={`Guide listing for ${c.name}`}
            onfocus={() => (open = c.id)}
            onchange={(e) => patch(c.id, e.currentTarget.value === AUTO ? { guideAuto: true } : { guideId: e.currentTarget.value })}
          >
            <option value={AUTO}>Automatic{!c.guideFixed ? `: ${c.guideId ? (names.get(c.guideId) ?? "matched") : "no match"}` : ""}</option>
            <option value="">None</option>
            {#if open === c.id}
              {#each lineup.guideChannels as g (g.id)}<option value={g.id}>{g.name}</option>{/each}
            {:else if c.guideFixed && c.guideId}
              <option value={c.guideId}>{names.get(c.guideId) ?? c.guideId}</option>
            {/if}
          </select>
        </td>
      </tr>
    {/each}
  </tbody>
</table>
{#if matches.length > PAGE}<p class="muted">Showing {PAGE} of {matches.length}. Search to narrow them.</p>{/if}

<style>
  table {
    width: 100%;
    border-collapse: collapse;
  }
  th,
  td {
    text-align: left;
    padding: 0.4rem 0.5rem;
    border-bottom: 1px solid var(--line);
  }
  select {
    max-width: 18rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
