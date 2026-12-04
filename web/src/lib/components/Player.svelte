<script lang="ts">
  import { withStreamToken, type PlaybackPlan } from "../api/client";
  import { planPlayback } from "../api/endpoints";
  import { browserCapabilities } from "../playback/capabilities";
  import { explain } from "../playback/explain";
  import { reportWhilePlaying } from "../playback/progress";

  interface Props {
    id: string;
    name: string;
    /** Report progress; off for extras, which keep no watch state. */
    report?: boolean;
    /** Ignore the saved resume point. */
    fromStart?: boolean;
    onclose: () => void;
  }
  const { id, name, report = true, fromStart = false, onclose }: Props = $props();

  let dialog = $state<HTMLDialogElement>();
  let video = $state<HTMLVideoElement>();
  let plan = $state<PlaybackPlan | null>(null);
  let problem = $state<string | null>(null);

  $effect(() => {
    if (dialog && !dialog.open) dialog.showModal();
  });

  // Ask the server how to play this item on this browser.
  $effect(() => {
    let live = true;
    plan = null;
    problem = null;
    browserCapabilities()
      .then((caps) => planPlayback(id, caps))
      .then(
        (p) => {
          if (!live) return;
          plan = p;
          if (p.mode !== "direct") problem = explain(p);
        },
        (e: unknown) => {
          if (live) problem = e instanceof Error ? e.message : String(e);
        },
      );
    return () => {
      live = false;
    };
  });

  $effect(() => {
    if (video && report) return reportWhilePlaying(video, id);
  });

  const src = $derived(plan?.mode === "direct" && plan.streamUrl ? withStreamToken(plan.streamUrl) : undefined);

  function start(): void {
    if (!video) return;
    if (!fromStart && plan?.resumeMs) video.currentTime = plan.resumeMs / 1000;
    video.play().catch(() => {}); // blocked autoplay leaves the controls to the viewer
  }
</script>

<dialog bind:this={dialog} onclose={onclose} aria-label={`Playing ${name}`}>
  <button class="close" type="button" onclick={() => dialog?.close()} aria-label="Close player">&times;</button>
  {#if src}
    <!-- Subtitle tracks arrive with transcoding, so there is no captions track yet. -->
    <!-- svelte-ignore a11y_media_has_caption -->
    <video
      bind:this={video}
      {src}
      controls
      playsinline
      preload="metadata"
      onloadedmetadata={start}
      onerror={() => (problem = "The browser couldn't play this file, although the server expected it to.")}
    ></video>
  {:else if !problem}
    <p class="note">Preparing playback&hellip;</p>
  {/if}
  {#if problem}<p class="note problem" role="alert">{problem}</p>{/if}
</dialog>

<style>
  dialog {
    width: 100vw;
    height: 100vh;
    max-width: none;
    max-height: none;
    margin: 0;
    padding: 0;
    border: 0;
    background: #000;
    color: var(--text, #fff);
    display: grid;
    place-items: center;
  }
  dialog:not([open]) {
    display: none;
  }
  dialog::backdrop {
    background: #000;
  }
  video {
    width: 100%;
    height: 100%;
    background: #000;
  }
  .close {
    position: absolute;
    top: 0.75rem;
    right: 1rem;
    z-index: 1;
    font-size: 1.6rem;
    line-height: 1;
    padding: 0.2rem 0.7rem;
    background: #0009;
  }
  .note {
    max-width: 32rem;
    padding: 1rem;
    text-align: center;
    color: var(--muted);
  }
  .problem {
    color: var(--error);
  }
</style>
