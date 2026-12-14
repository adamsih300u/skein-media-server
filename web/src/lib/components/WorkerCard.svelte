<script lang="ts">
  import { untrack } from "svelte";
  import type { Worker, WorkerSettings } from "../api/client";
  import { forgetWorker, setWorkerSettings } from "../api/endpoints";
  import { ago } from "../when";
  import EncoderReport from "./EncoderReport.svelte";
  import "./settings-form.css";

  let { worker, changed }: { worker: Worker; changed: () => void } = $props();

  const inherit = "";
  const fixed: Record<string, string> = { auto: "Automatic", software: "Software only" };

  // The form starts from the saved settings and stays put while the list refreshes.
  const start = untrack(() => worker.settings);
  let enabled = $state(start.enabled);
  let encoder = $state(start.encoder ?? inherit);
  let ahead = $state<number | null>(start.aheadSeconds ?? null);
  let maxSessions = $state<number | null>(start.maxSessions ?? null);
  let backgroundJobs = $state<number | null>(start.backgroundJobs ?? null);
  let busy = $state(false);
  let saved = $state(false);
  let error = $state<string | null>(null);

  const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

  /** Hardware encoders this worker's own test encode passed, plus the one saved. */
  const choices = $derived.by((): string[] => {
    const names = new Set<string>(["auto", "software"]);
    for (const c of worker.report?.codecs ?? []) {
      if (c.codec !== "h264") continue;
      for (const e of c.encoders) if (e.hardware && e.status === "ready") names.add(e.name);
    }
    if (encoder !== inherit) names.add(encoder);
    return [...names];
  });

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    busy = true;
    saved = false;
    error = null;
    const body: WorkerSettings = { enabled };
    if (encoder !== inherit) body.encoder = encoder;
    if (ahead) body.aheadSeconds = ahead;
    if (maxSessions) body.maxSessions = maxSessions;
    if (backgroundJobs) body.backgroundJobs = backgroundJobs;
    try {
      await setWorkerSettings(worker.id, body);
      saved = true;
      changed();
    } catch (err) {
      error = message(err);
    } finally {
      busy = false;
    }
  }

  async function forget(): Promise<void> {
    error = null;
    try {
      await forgetWorker(worker.id);
      changed();
    } catch (err) {
      error = message(err);
    }
  }
  const TASKS = { convert: "Converting", markers: "Finding intros", speech: "Language filter" } as const;
</script>

<article>
  <header>
    <strong>{worker.name}</strong>
    <span class="badge" class:live={worker.online}>{worker.online ? "Connected" : "Offline"}</span>
    {#if worker.online}
      <span class="muted">{worker.arch} · {worker.version} · {worker.encoder} · {worker.active} live</span>
      {#if worker.task}<span class="badge live">{TASKS[worker.task]}</span>{/if}
      {#if worker.speech}<span class="badge live">Speech</span>{/if}
    {:else if worker.lastSeen}
      <span class="muted">last seen {ago(worker.lastSeen)}</span>
    {/if}
    {#if worker.keyName}<span class="muted">key: {worker.keyName}</span>{/if}
  </header>

  <form class="settings" onsubmit={save}>
    <label class="check">
      <input type="checkbox" bind:checked={enabled} />
      Takes new videos
    </label>
    <label>
      Encoder
      <select bind:value={encoder}>
        <option value={inherit}>Same as Admin &gt; Transcode</option>
        {#each choices as c (c)}
          <option value={c}>{fixed[c] ?? c}</option>
        {/each}
      </select>
    </label>
    <label>
      Convert ahead of the viewer (seconds)
      <input type="number" min="30" max="1800" placeholder="Same as Admin > Transcode" bind:value={ahead} />
    </label>
    <label>
      Live transcodes
      <input type="number" min="1" max="64" placeholder="Same as Admin > Transcode" bind:value={maxSessions} />
    </label>
    <label>
      Background jobs
      <input type="number" min="1" max="8" placeholder="Same as Admin > Transcode" bind:value={backgroundJobs} />
    </label>
    {#if !worker.report && worker.online}
      <p class="muted">This worker is still testing its encoders. Hardware choices appear when it finishes.</p>
    {/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row">
      <button type="submit" disabled={busy}>Save</button>
      {#if saved}<span class="muted">Saved. The worker applies it within 5 seconds.</span>{/if}
      {#if !worker.online}
        <button type="button" class="danger" onclick={forget}>Forget worker</button>
      {/if}
    </div>
  </form>

  {#if worker.report}
    <details>
      <summary>Codecs</summary>
      <EncoderReport report={worker.report} />
    </details>
  {/if}
</article>

<style>
  article {
    border: 1px solid var(--line);
    border-radius: 0.5rem;
    padding: 0.75rem 1rem;
  }
  header {
    display: flex;
    gap: 0.6rem;
    align-items: baseline;
    flex-wrap: wrap;
    margin-bottom: 0.6rem;
  }
  .check {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
  .badge {
    font-size: 0.75rem;
    padding: 0.05rem 0.5rem;
    border-radius: 1rem;
    border: 1px solid var(--line);
    color: var(--muted);
  }
  .badge.live {
    color: #4caf7d;
    border-color: #4caf7d;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  summary {
    cursor: pointer;
    color: var(--muted);
  }
</style>
