<script lang="ts">
  import type { LiveChannel } from "../../api/client";
  import { playLiveChannel, stopLiveSession } from "../../api/livetvEndpoints";
  import { takeFocus } from "../../audioFocus";
  import { attachHls, type HlsSession } from "../../playback/hls";

  // A channel, full window. Closing it frees the tuner.
  interface Props {
    channel: LiveChannel;
    onclose: () => void;
  }
  const { channel, onclose }: Props = $props();

  let video = $state<HTMLVideoElement>();
  let tuning = $state(true);
  let error = $state<string | null>(null);

  $effect(() => {
    const element = video;
    const id = channel.id;
    if (!element) return;
    let closed = false;
    let session: string | undefined;
    let hls: HlsSession | undefined;
    const release = (): void => {
      if (session) void stopLiveSession(session).catch(() => {});
      session = undefined;
    };
    takeFocus("livetv", () => element.pause());
    void (async () => {
      try {
        const started = await playLiveChannel(id);
        session = started.sessionId;
        if (closed) return release();
        hls = await attachHls(element, started.hlsUrl, 0, (m) => (error = m));
        if (closed) return hls.stop();
        tuning = false;
        await element.play().catch(() => {}); // autoplay may need a click
      } catch (e) {
        tuning = false;
        error = e instanceof Error ? e.message : String(e);
      }
    })();
    addEventListener("pagehide", release);
    return () => {
      closed = true;
      removeEventListener("pagehide", release);
      hls?.stop();
      release();
    };
  });
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && onclose()} />

<div class="live" role="dialog" aria-label={`Live: ${channel.name}`}>
  <div class="bar">
    <strong>{channel.number} {channel.name}</strong>
    <button type="button" onclick={onclose}>Close</button>
  </div>
  <!-- svelte-ignore a11y_media_has_caption -->
  <video bind:this={video} controls playsinline></video>
  {#if tuning}<p class="note">Tuning…</p>{/if}
  {#if error}<p class="note error">{error}</p>{/if}
</div>

<style>
  .live {
    position: fixed;
    inset: 0;
    z-index: 50;
    display: grid;
    grid-template-rows: auto 1fr;
    background: #000;
    color: #fff;
  }
  .bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 1rem;
  }
  video {
    width: 100%;
    height: 100%;
    min-height: 0;
  }
  .note {
    position: absolute;
    inset: 45% 1rem auto;
    text-align: center;
  }
  .error {
    color: var(--error);
  }
</style>
