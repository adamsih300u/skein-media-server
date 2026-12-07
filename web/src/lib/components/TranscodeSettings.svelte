<script lang="ts">
  import type { TranscodeSettings, TranscodeSettingsView } from "../api/client";
  import { getTranscodeSettings, setTranscodeSettings } from "../api/endpoints";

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
  <form onsubmit={save}>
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
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button class="primary" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved.</span>{/if}
    </div>
  </form>
{:else if error}
  <p class="error">{error}</p>
{/if}

<style>
  form {
    display: grid;
    gap: 1rem;
    max-width: 28rem;
    margin-bottom: 2rem;
  }
  label {
    display: grid;
    gap: 0.35rem;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .row {
    display: flex;
    gap: 0.75rem;
    align-items: center;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
    margin: 0;
  }
  .error {
    color: var(--error);
    margin: 0;
  }
</style>
