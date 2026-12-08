<script lang="ts">
  import type { LiveFeed, LiveLineup } from "../../api/client";
  import { listLiveChannels, listLiveFeeds } from "../../api/livetvEndpoints";
  import ChannelsAdmin from "./ChannelsAdmin.svelte";
  import FeedsAdmin from "./FeedsAdmin.svelte";

  let feeds = $state<LiveFeed[]>([]);
  let lineup = $state<LiveLineup | undefined>(undefined);
  let error = $state<string | null>(null);

  async function refresh(): Promise<void> {
    try {
      [feeds, lineup] = await Promise.all([listLiveFeeds(), listLiveChannels()]);
      error = null;
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
  // The server reads new sources in the background.
  const reading = $derived(feeds.some((f) => !f.refreshedAt && !f.error));
  $effect(() => void refresh());
  $effect(() => {
    if (!reading) return;
    const t = setInterval(() => void refresh(), 2000);
    return () => clearInterval(t);
  });
</script>

{#if error}<p class="error">{error}</p>{/if}
<FeedsAdmin {feeds} onchange={refresh} />
{#if lineup?.channels.length}<ChannelsAdmin {lineup} onchange={refresh} />{/if}
<p class="muted">Give people access under Users, with their libraries. Admins can always watch.</p>

<style>
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
