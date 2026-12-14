<script lang="ts">
  import type { ConvertAudio } from "../../api/client";
  import { audioCodecLabels, audioSourceLabels, channelLabels, type AudioSource } from "./profileForm";

  interface Props {
    audio: ConvertAudio;
  }
  let { audio = $bindable() }: Props = $props();
  const encode = $derived(audio.mode === "encode");

  function toggle(c: AudioSource): void {
    const list = audio.sources ?? [];
    audio.sources = list.includes(c) ? list.filter((x) => x !== c) : [...list, c];
  }
</script>

<fieldset>
  <legend>Audio</legend>
  <label>
    Tracks
    <select bind:value={audio.mode}>
      <option value="copy">Copy as they are</option>
      <option value="encode">Encode</option>
    </select>
  </label>
  {#if encode}
    <label>
      Codec
      <select bind:value={audio.codec}>
        {#each Object.entries(audioCodecLabels) as [k, label] (k)}<option value={k}>{label}</option>{/each}
      </select>
    </label>
    <label>
      Channels
      <select bind:value={audio.channels}>
        {#each channelLabels as [n, label] (n)}<option value={n}>{label}</option>{/each}
      </select>
    </label>
    <label>
      Bitrate per channel (kbps)
      <input type="number" min="16" max="256" required bind:value={audio.kbpsPerChannel} />
      <span class="muted">Stereo at 64 is 128 kbps. 5.1 at 64 is 384 kbps.</span>
    </label>
    <label class="check"><input type="checkbox" bind:checked={audio.keepOriginal} /> Keep the original track too</label>
    <fieldset>
      <legend>Encode only these source codecs</legend>
      {#each Object.entries(audioSourceLabels) as [k, label] (k)}
        <label class="check">
          <input type="checkbox" checked={audio.sources?.includes(k as AudioSource)} onchange={() => toggle(k as AudioSource)} />
          {label}
        </label>
      {/each}
      <span class="muted">Other tracks are copied. Leave all unchecked to encode any codec.</span>
    </fieldset>
  {/if}
  <label class="check"><input type="checkbox" bind:checked={audio.dropExtras} /> Drop commentary and description tracks</label>
</fieldset>

<style>
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
</style>
