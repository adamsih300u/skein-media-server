<script lang="ts">
  import type { TranscodeSettings, TranscodeSettingsView } from "../api/client";
  import { getTranscodeSettings, setTranscodeSettings } from "../api/endpoints";
  import "./settings-form.css";

  const encoderLabels: Record<string, string> = {
    auto: "Automatic (hardware when it works)",
    software: "Software only",
  };
  const gb = (mb: number): number => Math.round((mb / 1024) * 100) / 100;

  let view = $state<TranscodeSettingsView | null>(null);
  let form = $state<TranscodeSettings | null>(null);
  let busy = $state(false);
  let saved = $state(false);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  function show(next: TranscodeSettingsView): void {
    view = next;
    form = { ...next.settings };
  }

  $effect(() => {
    getTranscodeSettings()
      .then(show)
      .catch((err: unknown) => (error = message(err)));
  });

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!form) return;
    busy = true;
    saved = false;
    error = null;
    try {
      show(await setTranscodeSettings(form));
      saved = true;
    } catch (err) {
      error = message(err);
    } finally {
      busy = false;
    }
  }
</script>

<h2>Transcode settings</h2>
{#if view && form}
  <form class="settings" onsubmit={save}>
    <label>
      Convert ahead of the viewer (seconds)
      <input type="number" min="30" max="1800" required bind:value={form.aheadSeconds} />
    </label>
    {#if view.scratch}
      <p class="muted">
        Streams share the {gb(view.scratch.sizeMb)} GB scratch space evenly. Its size is set where the server is
        deployed (SKEIN_TRANSCODE_SIZE).
      </p>
    {/if}
    <label>
      Video encoder
      <select bind:value={form.encoder}>
        {#each view.encoderChoices as c (c)}<option value={c}>{encoderLabels[c] ?? c}</option>{/each}
      </select>
    </label>
    {#if view.activeEncoder}<p class="muted">New videos use {view.activeEncoder}.</p>{/if}
    <label>
      Background jobs
      <input type="number" min="1" max="8" required bind:value={form.backgroundJobs} />
      <span class="muted">Conversions, intro detection and language listening a machine runs at once. At most one is a conversion. A video stops them.</span>
    </label>
    <label>
      Live transcodes
      <input type="number" min="0" max="64" required bind:value={form.liveTranscodes} />
      <span class="muted">Most videos a machine live-transcodes at once. 0 means no limit. A video past the limit is refused, and the viewer tries again.</span>
    </label>
    <p class="muted">You can set both for one machine under Admin &gt; Workers.</p>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button class="primary" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved.</span>{/if}
    </div>
  </form>
{:else if error}
  <p class="settings error">{error}</p>
{/if}

