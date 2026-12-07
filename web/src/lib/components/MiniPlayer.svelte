<script lang="ts">
  import { imageUrl } from "../images";
  import { music } from "../music/engine.svelte";
  import { gainLabels, nextGainMode } from "../music/replaygain";
  import { loudness } from "../playback/loudness.svelte";
  import AudioBar from "./AudioBar.svelte";
  import Icon from "./Icon.svelte";
  import PlayerButton from "./PlayerButton.svelte";
  import QueuePanel from "./QueuePanel.svelte";
  import VolumeSlider from "./VolumeSlider.svelte";

  // The music buttons, in the shared audio bar, shown while anything is queued.
  const entry = $derived(music.entry);
  const art = $derived(entry?.art ? imageUrl(entry.art, "primary", 96) : undefined);

  let showQueue = $state(false);
  $effect(() => {
    if (!entry) showQueue = false;
  });
</script>

{#if entry}
  {#if showQueue}<QueuePanel onclose={() => (showQueue = false)} />{/if}
  <AudioBar
    label="Music player"
    title={entry.title}
    line={music.error ?? (music.waiting ? "Loading…" : music.line)}
    {art}
    time={music.time}
    duration={music.duration}
    live={entry.kind === "station"}
    onseek={(s) => music.seek(s)}
  >
    {#snippet transport()}
      <PlayerButton class="wide" label="Shuffle" icon="shuffle" size={18} aria-pressed={music.shuffle} onclick={() => music.toggleShuffle()} />
      <PlayerButton label="Previous" icon="previous" size={20} onclick={() => music.prev()} />
      <PlayerButton label={music.paused ? "Play" : "Pause"} icon={music.paused ? "play" : "pause"} size={26} onclick={() => music.toggle()} />
      <PlayerButton label="Next" icon="next" size={20} onclick={() => music.next()} />
      <PlayerButton class={["wide", { on: music.repeat !== "off" }]} label={`Repeat ${music.repeat}`} icon="repeat" size={18} onclick={() => music.cycleRepeat()}>
        {#if music.repeat === "one"}<sup>1</sup>{/if}
      </PlayerButton>
    {/snippet}
    {#snippet options()}
      <PlayerButton
        class={["wide", { on: music.gainMode !== "off" }]}
        label={gainLabels[music.gainMode]}
        title={`${gainLabels[music.gainMode]} (ReplayGain). Click to change.`}
        onclick={() => music.setGainMode(nextGainMode(music.gainMode))}
      >
        <Icon name="audio" size={16} /><small>{music.gainMode === "off" ? "Off" : music.gainMode === "track" ? "Track" : "Album"}</small>
      </PlayerButton>
      <div class="wide">
        <VolumeSlider level={loudness.level} muted={loudness.muted} onlevel={loudness.set} onmute={loudness.toggleMute} />
      </div>
      <PlayerButton label="Queue" aria-pressed={showQueue} onclick={() => (showQueue = !showQueue)}><small>☰ {music.queue.length}</small></PlayerButton>
      <PlayerButton label="Close player" onclick={() => music.clear()}>✕</PlayerButton>
    {/snippet}
  </AudioBar>
{/if}
