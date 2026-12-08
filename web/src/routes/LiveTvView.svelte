<script lang="ts">
  import type { LiveChannel, LiveGuide, LiveProgram } from "../lib/api/client";
  import { getLiveGuide } from "../lib/api/livetvEndpoints";
  import GuideGrid from "../lib/components/livetv/GuideGrid.svelte";
  import LivePlayer from "../lib/components/livetv/LivePlayer.svelte";
  import { wallClock } from "../lib/wallClock.svelte";

  let guide = $state<LiveGuide | undefined>(undefined);
  let error = $state<string | null>(null);
  let playing = $state<LiveChannel | undefined>(undefined);
  let picked = $state<{ channel: LiveChannel; program: LiveProgram } | undefined>(undefined);

  const when = new Intl.DateTimeFormat(undefined, { weekday: "short", hour: "numeric", minute: "2-digit" });
  const now = $derived(wallClock.now);

  async function load(): Promise<void> {
    try {
      guide = await getLiveGuide();
      error = null;
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
  $effect(() => {
    void load();
    const t = setInterval(() => void load(), 5 * 60_000);
    return () => clearInterval(t);
  });
</script>

<main>
  <h1>Live TV</h1>
  {#if error}<p class="error">{error}</p>{/if}
  {#if picked}
    <section class="picked">
      <h2>{picked.program.title}</h2>
      <p class="muted">
        {picked.channel.name} · {when.format(Date.parse(picked.program.start))}
        {#if picked.program.episode} · {picked.program.episode}{/if}
        {#if picked.program.rating} · {picked.program.rating}{/if}
      </p>
      {#if picked.program.subtitle}<p>{picked.program.subtitle}</p>{/if}
      {#if picked.program.description}<p>{picked.program.description}</p>{/if}
      <button type="button" class="primary" onclick={() => (playing = picked?.channel)}>Watch {picked.channel.name}</button>
    </section>
  {/if}
  {#if guide}
    {#if guide.channels.length}
      <GuideGrid {guide} {now} onplay={(c) => (playing = c)} onpick={(channel, program) => (picked = { channel, program })} />
    {:else}
      <p class="muted">No channels yet. An admin adds them under Admin, Live TV.</p>
    {/if}
  {/if}
</main>

{#if playing}
  {#key playing.id}<LivePlayer channel={playing} onclose={() => (playing = undefined)} />{/key}
{/if}

<style>
  main {
    padding: 1.5rem 2rem;
  }
  h1 {
    margin-top: 0;
  }
  .picked {
    max-width: 48rem;
    margin-bottom: 1.5rem;
  }
  .picked h2 {
    margin: 0;
  }
  .muted {
    color: var(--muted);
  }
  .error {
    color: var(--error);
  }
</style>
