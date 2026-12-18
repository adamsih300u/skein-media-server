<script lang="ts">
  import { untrack } from "svelte";
  import type { ConvertProfileInput } from "../../api/client";
  import "../settings-form.css";
  import AudioFields from "./AudioFields.svelte";
  import ScheduleFields from "./ScheduleFields.svelte";
  import { codecLabels, defaultSources, emptyAudio, heightLabels, modeLabels, parseLanguages, sourceLabels, sourceTypeLabels, type SourceCodec } from "./profileForm";

  interface Props {
    value: ConvertProfileInput;
    zone?: string;
    busy: boolean;
    error: string | null;
    onsave: (v: ConvertProfileInput) => void;
    oncancel: () => void;
  }
  const { value, zone = "", busy, error, onsave, oncancel }: Props = $props();

  // The form edits its own copy; the parent mounts a new form per profile.
  const start = untrack(() => value);
  let form = $state<ConvertProfileInput>({
    ...start,
    source: start.source ?? "standard",
    hdr: start.hdr ?? false,
    audio: { ...emptyAudio(), ...start.audio },
    schedule: (start.schedule ?? []).map((w) => ({ ...w, days: [...w.days] })),
  });
  let languages = $state((start.languages ?? []).join(", "));
  const encodes = $derived(form.mode !== "copy");
  const sourceHelp = $derived(
    form.source === "grain"
      ? form.codec === "av1"
        ? "Software only. AV1 removes the grain and the player redraws it. Needs CRF."
        : "Software only. Keeps the grain, so files stay larger. Set a lower minimum saving."
      : form.source === "animation"
        ? "Tunes H.264 and H.265 software encoders for flat colour."
        : "Interlaced files are deinterlaced automatically.",
  );
  let sources = $state<SourceCodec[]>([...(start.sourceCodecs ?? [])]);

  // A new target resets the list only while it still holds the old default.
  function retarget(): void {
    const prev = defaultSources(previous);
    const untouched = sources.length === prev.length && prev.every((c) => sources.includes(c));
    previous = form.codec ?? "h265";
    if (untouched) sources = [...defaultSources(previous)];
  }
  let previous = start.codec ?? "h265";

  function submit(e: SubmitEvent): void {
    e.preventDefault();
    onsave({ ...form, maxHeight: encodes ? (form.maxHeight ?? 0) : 0, source: encodes ? (form.source ?? "standard") : "standard", hdr: encodes && form.hdr === true, languages: parseLanguages(languages), sourceCodecs: sources });
  }
</script>

<form class="settings" onsubmit={submit}>
  <label>
    Name
    <input required bind:value={form.name} />
  </label>
  <label>
    Method
    <select bind:value={form.mode}>
      {#each Object.entries(modeLabels) as [k, label] (k)}<option value={k}>{label}</option>{/each}
    </select>
  </label>
  {#if encodes}
    <label>
      Video codec
      <select bind:value={form.codec} onchange={retarget}>
        {#each Object.entries(codecLabels) as [k, label] (k)}<option value={k}>{label}</option>{/each}
      </select>
    </label>
    {#if form.mode === "crf"}
      <label>
        CRF (lower is better quality)
        <input type="number" min="0" max="51" required bind:value={form.crf} />
      </label>
    {:else}
      <label>
        VMAF target (80 to 99)
        <input type="number" min="80" max="99" required bind:value={form.vmaf} />
      </label>
    {/if}
    <label>
      Resolution
      <select bind:value={form.maxHeight}>
        {#each heightLabels as [n, label] (n)}<option value={n}>{label}</option>{/each}
      </select>
      <span class="muted">Scales down only. A smaller picture stays as it is.</span>
    </label>
    <label>
      Source type
      <select bind:value={form.source}>
        {#each Object.entries(sourceTypeLabels) as [k, label] (k)}<option value={k}>{label}</option>{/each}
      </select>
      <span class="muted">{sourceHelp}</span>
    </label>
    <label class="check"><input type="checkbox" bind:checked={form.softwareOnly} /> Software encoding only</label>
    <label class="check"><input type="checkbox" bind:checked={form.hdr} /> Convert HDR</label>
    <span class="muted">HDR files encode in software and keep their HDR. Needs CRF and H.265 or AV1. Off skips HDR files.</span>
  {/if}
  <label>
    Minimum saving (percent)
    <input type="number" min="0" max="90" bind:value={form.minSavingPercent} />
    <span class="muted">A result that is not this much smaller is deleted and the job fails. 0 keeps any result.</span>
  </label>
  <fieldset>
    <legend>Convert only these source codecs</legend>
    {#each Object.entries(sourceLabels) as [k, label] (k)}
      <label class="check"><input type="checkbox" value={k} bind:group={sources} /> {label}</label>
    {/each}
    <span class="muted">Other files are skipped. Leave all unchecked to convert any codec.</span>
  </fieldset>
  {#if form.audio}<AudioFields bind:audio={form.audio} />{/if}
  {#if form.schedule}<ScheduleFields bind:windows={form.schedule} {zone} />{/if}
  <label>
    Languages to keep
    <input bind:value={languages} placeholder="eng, jpn" />
    <span class="muted">Audio and subtitles. Leave empty to keep every stream.</span>
  </label>
  <label>
    Result
    <select bind:value={form.output}>
      <option value="both">Keep both files</option>
      <option value="replace">Replace the original</option>
    </select>
  </label>
  {#if form.output === "replace"}
    <p class="warn">Replace deletes the original after the new file passes its checks. You cannot undo it.</p>
  {/if}
  {#if error}<p class="error">{error}</p>{/if}
  <div class="row">
    <button class="primary" disabled={busy}>Save</button>
    <button type="button" class="link" onclick={oncancel}>Cancel</button>
  </div>
</form>

<style>
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .warn {
    margin: 0;
    color: var(--error);
    font-size: 0.85rem;
  }
</style>
