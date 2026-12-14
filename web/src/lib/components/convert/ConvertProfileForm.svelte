<script lang="ts">
  import { untrack } from "svelte";
  import type { ConvertProfileInput } from "../../api/client";
  import "../settings-form.css";
  import { codecLabels, modeLabels, parseLanguages } from "./profileForm";

  interface Props {
    value: ConvertProfileInput;
    busy: boolean;
    error: string | null;
    onsave: (v: ConvertProfileInput) => void;
    oncancel: () => void;
  }
  const { value, busy, error, onsave, oncancel }: Props = $props();

  // The form edits its own copy; the parent mounts a new form per profile.
  const start = untrack(() => value);
  let form = $state<ConvertProfileInput>({ ...start });
  let languages = $state((start.languages ?? []).join(", "));
  const encodes = $derived(form.mode !== "copy");

  function submit(e: SubmitEvent): void {
    e.preventDefault();
    onsave({ ...form, languages: parseLanguages(languages) });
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
      <select bind:value={form.codec}>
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
    <label class="check"><input type="checkbox" bind:checked={form.softwareOnly} /> Software encoding only</label>
  {/if}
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
