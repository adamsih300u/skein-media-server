<script lang="ts">
  import type { EncoderStatus, TranscodeReport } from "../api/client";

  let { report }: { report: TranscodeReport } = $props();

  const labels: Record<EncoderStatus["status"], string> = {
    ready: "Ready",
    failed: "Failed",
    untested: "Not tested",
    builtin: "Built in",
  };
  const codecNames: Record<string, string> = { h264: "H.264", hevc: "HEVC", av1: "AV1", vp9: "VP9" };
  const name = (codec: string): string => codecNames[codec] ?? codec;
</script>

<p class="muted">
  ffmpeg {report.version || "(unknown version)"}
  {#each Object.entries(report.pins) as [k, v] (k)} · {k} {v.slice(0, 8)}{/each}
</p>

{#each report.codecs as c (c.codec)}
  <section>
    <h3>{name(c.codec)}</h3>
    {#if c.encoders.length === 0}
      <p class="muted">No encoder in this build.</p>
    {:else}
      <ul>
        {#each c.encoders as e (e.name)}
          <li>
            <code>{e.name}</code>
            <span class="muted">{e.hardware ? e.family : "software"}</span>
            <span class="badge {e.status}">{labels[e.status]}</span>
            {#if e.detail}<span class="muted detail">{e.detail}</span>{/if}
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/each}

{#if report.devices.length > 0}
  <section>
    <h3>Devices</h3>
    <ul>
      {#each report.devices as d (d.path)}
        <li>
          <code>{d.path}</code>
          <span class="badge {d.present ? 'ready' : 'failed'}">{d.present ? "Present" : "Missing"}</span>
        </li>
      {/each}
    </ul>
  </section>
{/if}

<style>
  h3 {
    margin: 1.25rem 0 0.4rem;
    font-size: 1rem;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: 0.4rem;
  }
  li {
    display: flex;
    gap: 0.6rem;
    align-items: baseline;
    flex-wrap: wrap;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .detail {
    flex-basis: 100%;
  }
  .badge {
    font-size: 0.75rem;
    padding: 0.05rem 0.5rem;
    border-radius: 1rem;
    border: 1px solid var(--line);
  }
  .badge.ready {
    color: #4caf7d;
    border-color: #4caf7d;
  }
  .badge.failed {
    color: var(--error);
    border-color: var(--error);
  }
</style>
