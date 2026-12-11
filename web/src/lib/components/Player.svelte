<script lang="ts">
  import { ApiError, withStreamToken, type Chapter, type Item, type Markers, type PlaybackPlan } from "../api/client";
  import { TrickplayFrames } from "../playback/trickplay";
  import { getFollowingEpisode, getMarkers, getSubtitle, listChapters, planPlayback, setCaptionsPreference } from "../api/endpoints";
  import { browserCapabilities } from "../playback/capabilities";
  import { PlayerController } from "../playback/controller.svelte";
  import { explain } from "../playback/explain";
  import { attachHls, type HlsSession } from "../playback/hls";
  import { Idle } from "../playback/idle.svelte";
  import { announce } from "../nowPlaying";
  import { bindVideo } from "../party/bind";
  import { PartySession } from "../party/session.svelte";
  import { handleKey } from "../playback/keys";
  import { reportWhilePlaying } from "../playback/progress";
  import { showSubtitle } from "../playback/tracks";
  import { defaultCaptions } from "../playback/captions";
  import { userLook } from "../userLook.svelte";
  import CaptionLayer from "./CaptionLayer.svelte";
  import ControlBar from "./ControlBar.svelte";
  import GestureLayer from "./GestureLayer.svelte";
  import NextEpisode from "./NextEpisode.svelte";
  import SkipIntro from "./SkipIntro.svelte";
  import StatsOverlay from "./StatsOverlay.svelte";

  interface Props {
    id: string;
    name: string;
    /** Year, or episode code, shown under the title. */
    detail?: string | undefined;
    /** Clear-logo URL, shown in place of the name. */
    logo?: string | undefined;
    /** Ignore the saved resume point. */
    fromStart?: boolean;
    /** A watch-together room to follow; the room, not the resume point, decides where to start. */
    party?: string | undefined;
    /** Plays the episode that follows; without it the player offers no Next episode button. */
    onnext?: ((item: Item) => void) | undefined;
    onclose: () => void;
  }
  const { id, name, detail, logo, fromStart = false, party, onnext, onclose }: Props = $props();

  const room = $derived(party ? new PartySession(party) : undefined);
  $effect(() => {
    if (video && room) return bindVideo(video, room);
  });

  let dialog = $state<HTMLDialogElement>();
  let video = $state<HTMLVideoElement>();
  let plan = $state<PlaybackPlan | null>(null);
  let problem = $state<string | null>(null);

  // The viewer's choices. A new audio track needs a new plan, and carries the
  // position over; subtitles are text laid over whichever plan is playing.
  let audioIndex = $state<number | undefined>();
  // The filter for this playback only; undefined follows the account setting.
  let filterChoice = $state<boolean | undefined>();
  let subIndex = $state<number | null>(null);
  let cueText = $state("");
  let subChosen = false; // once you pick, the server's starting track no longer applies
  let startAt = $state<number | null>(null);
  let showStats = $state(false);
  let hls = $state<HlsSession | null>(null);

  // After a dropped stream or a server restart: wait, re-plan, and resume
  // from where playback stopped. Gives up after a few tries.
  const MAX_RETRIES = 6;
  let attempt = $state(0);
  let retries = 0;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  function recover(): boolean {
    if (retries >= MAX_RETRIES) return false;
    retries++;
    const at = video?.currentTime;
    if (at) startAt = at;
    problem = "Connection lost. Reconnecting…";
    clearTimeout(retryTimer);
    retryTimer = setTimeout(() => attempt++, Math.min(1000 * 2 ** retries, 15000));
    return true;
  }
  $effect(() => () => clearTimeout(retryTimer));
  function playing(): void {
    retries = 0;
    problem = null;
  }

  // The controls show while the viewer is active, then fade.
  const idle = new Idle();
  const ctl = new PlayerController();
  $effect(() => {
    idle.wake();
    return idle.stop;
  });
  $effect(() => {
    if (video && dialog) return ctl.attach(video, dialog);
  });

  $effect(() => {
    if (dialog && !dialog.open) dialog.showModal();
  });

  // Ask the server how to play this item on this browser.
  $effect(() => {
    let live = true;
    plan = null;
    if (attempt === 0) problem = null;
    const wanted = audioIndex; // read here: reads inside .then() are not tracked, so a new pick would not re-plan
    const filter = filterChoice;
    browserCapabilities()
      .then((caps) => planPlayback(id, caps, wanted, filter))
      .then(
        (p) => {
          if (!live) return;
          plan = p;
          if (!subChosen && p.subtitleIndex !== undefined) subIndex = p.subtitleIndex;
          if (p.mode !== "direct" && !p.hlsUrl) problem = explain(p);
        },
        (e: unknown) => {
          if (!live) return;
          if (e instanceof ApiError) problem = e.message; // the server answered: retrying won't change it
          else if (!recover()) problem = e instanceof Error ? e.message : String(e);
        },
      );
    return () => {
      live = false;
    };
  });

  $effect(() => {
    // Extras keep no watch state, but their viewing time still counts toward a budget.
    if (video) return reportWhilePlaying(video, id);
  });

  $effect(() => {
    const el = video;
    if (!el) return;
    return announce(() => ({
      kind: "item",
      id,
      positionMs: el.currentTime * 1000,
      ...(Number.isFinite(el.duration) ? { durationMs: Math.round(el.duration * 1000) } : {}),
      paused: el.paused,
    }));
  });

  // Chapter marks are optional: a failure just leaves the chapter buttons out.
  let chapters = $state<Chapter[]>([]);
  $effect(() => {
    let live = true;
    chapters = [];
    listChapters(id).then(
      (c) => live && (chapters = c),
      () => {},
    );
    return () => {
      live = false;
    };
  });

  // Markers are optional too: without them there is no Skip intro button.
  let markers = $state<Markers>({});
  $effect(() => {
    let live = true;
    markers = {};
    getMarkers(id).then(
      (m) => live && (markers = m),
      () => {},
    );
    return () => {
      live = false;
    };
  });

  // The next episode is optional too: after the last one there is no button.
  let following = $state<Item | undefined>();
  $effect(() => {
    let live = true;
    following = undefined;
    if (onnext)
      getFollowingEpisode(id).then(
        (n) => live && (following = n),
        () => {},
      );
    return () => {
      live = false;
    };
  });

  // Preview frames are optional: without them the scrub bar shows only the time.
  let frames = $state<TrickplayFrames | null>(null);
  $effect(() => {
    let live = true;
    let opened: TrickplayFrames | null = null;
    frames = null;
    void TrickplayFrames.open(id).then((f) => {
      if (live) frames = opened = f;
      else f?.close();
    });
    return () => {
      live = false;
      opened?.close();
    };
  });

  function keys(e: KeyboardEvent): void {
    idle.wake();
    if (video && handleKey(e, ctl, chapters)) e.preventDefault();
  }

  const src = $derived(plan?.mode === "direct" && plan.streamUrl ? withStreamToken(plan.streamUrl) : undefined);
  const hlsUrl = $derived(plan?.hlsUrl);
  const resumeSec = $derived(startAt ?? (!fromStart && plan?.resumeMs ? plan.resumeMs / 1000 : 0));

  // Converted or repackaged plans arrive as HLS.
  $effect(() => {
    if (!video || !hlsUrl) return;
    let session: HlsSession | null = null;
    let live = true;
    attachHls(video, hlsUrl, resumeSec, (m) => {
      if (!recover()) problem = m;
    }).then(
      (s) => {
        if (live) hls = session = s;
        else s.stop();
      },
      (e: unknown) => {
        if (live) problem = `Couldn't start the HLS player: ${e instanceof Error ? e.message : String(e)}`;
      },
    );
    return () => {
      live = false;
      hls = null;
      session?.stop();
    };
  });

  // Chosen subtitles: fetched as text, so they work for direct play and HLS alike.
  $effect(() => {
    const el = video;
    const track = plan?.subtitleTracks?.find((t) => t.index === subIndex);
    if (!el || !track) return;
    let live = true;
    let remove = (): void => {};
    getSubtitle(id, track.index).then(
      (vtt) => {
        if (live) remove = showSubtitle(el, vtt, track, (t) => (cueText = t));
      },
      (e: unknown) => {
        if (live) problem = `Couldn't load subtitles: ${e instanceof Error ? e.message : String(e)}`;
      },
    );
    return () => {
      live = false;
      remove();
    };
  });

  function chooseSubtitle(index: number | null): void {
    subChosen = true;
    subIndex = index;
    setCaptionsPreference(index !== null).catch(() => {}); // the choice still applies to this title
  }

  function chooseAudio(index: number): void {
    if (index === (audioIndex ?? plan?.audioIndex)) return;
    startAt = video?.currentTime ?? null;
    audioIndex = index;
  }

  // The audio menu offers the switch for a title the filter covers, and keeps
  // it once you have turned the filter off. Undefined hides the row.
  const filterRow = $derived.by((): boolean | undefined => {
    const mark = plan?.languageFilter;
    if (!mark) return undefined;
    return mark === "filtered" || filterChoice !== undefined ? mark === "filtered" : undefined;
  });

  function chooseFilter(on: boolean): void {
    startAt = video?.currentTime ?? null;
    filterChoice = on;
  }

  function start(): void {
    if (!video || room) return;
    if (resumeSec) video.currentTime = resumeSec;
    video.play().catch(() => {}); // blocked autoplay leaves the controls to the viewer
  }

  // Direct play only: hls.js reports and recovers from its own errors.
  function failed(): void {
    if (recover()) return;
    const e = video?.error;
    problem = `The browser couldn't play this file, although the server expected it to${e ? ` (media error ${e.code}${e.message ? `: ${e.message}` : ""})` : ""}.`;
  }

  function ready(): void {
    if (!room) video?.play().catch(() => {});
  }
</script>

<svelte:window onpointermove={idle.wake} onkeydown={keys} />

<dialog bind:this={dialog} class:idle={!idle.awake && !ctl.paused} onclose={onclose} aria-label={`Playing ${name}`}>
  {#if src || hlsUrl}
    <!-- Subtitles are added as <track> elements when the viewer picks one. -->
    <!-- svelte-ignore a11y_media_has_caption -->
    <video
      bind:this={video}
      {src}
      playsinline
      preload="metadata"
      onloadedmetadata={src ? start : ready}
      onerror={src ? failed : undefined}
      onplaying={playing}
    ></video>
  {:else if !problem}
    <p class="note">Preparing playback&hellip;</p>
  {/if}
  <CaptionLayer text={cueText} look={userLook.current?.captions ?? defaultCaptions} />
  <GestureLayer {ctl} ontap={idle.toggle} onwake={idle.wake} />
  <ControlBar
    {ctl}
    {name}
    {detail}
    {logo}
    audio={plan?.audioTracks ?? []}
    subtitles={plan?.subtitleTracks ?? []}
    audioIndex={plan?.audioIndex}
    languageFilter={filterRow}
    {subIndex}
    stats={showStats}
    {chapters}
    {frames}
    awake={idle.awake || ctl.paused}
    onaudio={chooseAudio}
    onfilter={chooseFilter}
    onsub={chooseSubtitle}
    onstats={() => (showStats = !showStats)}
    onclose={() => dialog?.close()}
  />
  <SkipIntro {ctl} intro={markers.intro} awake={idle.awake || ctl.paused} />
  {#if onnext}
    <NextEpisode {ctl} credits={markers.credits} next={following} awake={idle.awake || ctl.paused} {onnext} />
  {/if}
  {#if room}
    <p class="room" class:idle={!idle.awake && !ctl.paused}>
      {#if room.status === "closed"}{room.error}{:else if room.state}Watching together: {room.state.members.join(", ")}{:else}Joining the room&hellip;{/if}
    </p>
  {/if}
  {#if plan?.languageFilter === "notFiltered"}
    <p class="room unfiltered" class:idle={!idle.awake && !ctl.paused}>Not filtered</p>
  {/if}
  {#if plan && showStats}<StatsOverlay {plan} {video} bandwidth={() => hls?.bandwidth() ?? 0} />{/if}
  {#if problem}<p class="note problem" role="alert">{problem}</p>{/if}
</dialog>

<style>
  dialog {
    /* Where Skip intro and Next episode sit while the controls show: above the clock. */
    --overlay-raised: 10.5rem;
    width: 100vw;
    height: 100dvh;
    max-width: none;
    max-height: none;
    margin: 0;
    padding: 0;
    border: 0;
    background: #000;
    color: var(--text, #fff);
    overflow: hidden;
  }
  /* The page behind a modal dialog must not scroll. */
  :global(html:has(dialog[open])) {
    overflow: hidden;
  }
  /* The pointer hides with the controls. */
  dialog.idle {
    cursor: none;
  }
  dialog:not([open]) {
    display: none;
  }
  dialog::backdrop {
    background: #000;
  }
  video {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: contain;
    background: #000;
  }
  .note {
    position: absolute;
    left: 50%;
    top: 4rem;
    transform: translateX(-50%);
    max-width: 32rem;
    margin: 0;
    padding: 0.6rem 1rem;
    text-align: center;
    color: var(--muted);
    background: #000c;
  }
  .problem {
    color: var(--error);
  }
  .room {
    position: absolute;
    right: 1rem;
    top: 1rem;
    margin: 0;
    padding: 0.35rem 0.8rem;
    border-radius: 1rem;
    font-size: 0.85rem;
    background: #000a;
    transition: opacity 0.3s;
  }
  .unfiltered {
    top: 3.25rem;
  }
  .room.idle {
    opacity: 0;
  }
</style>
