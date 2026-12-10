<script lang="ts">
  import type { EncoderStatus, TranscodeReport } from "../api/client";
  import { buildLine, deviceName, unavailable } from "./encoderView";

  let { report }: { report: TranscodeReport } = $props();

  const labels: Record<EncoderStatus["status"], string> = {
    ready: "Ready",
    failed: "Failed",
    untested: "Not tested",
    builtin: "Built in",
  };
  const codecNames: Record<string, string> = { h264: "H.264", hevc: "HEVC", av1: "AV1", vp9: "VP9", mpeg2video: "MPEG-2" };
  const name = (codec: string): string => codecNames[codec] ?? codec;

  type Decoder = TranscodeReport["decoders"][number];
  const decoders = $derived(new Map(report.decoders.map((d) => [d.codec, d])));
  const decodeLabels: Record<Decoder["status"], string> = { hardware: "Hardware", software: "Software", none: "None" };
  const decodeBadge: Record<Decoder["status"], string> = { hardware: "ready", software: "", none: "failed" };
  const via = (d: Decoder): string => [d.via, d.profiles?.join(", ")].filter(Boolean).join(" · ");
  // MPEG-2 is a source format only: it has a decode row and no encoder section.
  const decodeOnly = $derived(report.decoders.filter((d) => !report.codecs.some((c) => c.codec === d.codec)));

  const present = $derived(report.devices.filter((d) => d.present).map((d) => deviceName(d.path)));
  const missing = $derived(report.devices.filter((d) => !d.present).map((d) => d.path));
</script>

{#snippet decode(d: Decoder | undefined)}
  {#if d}
    <p class="line">
      <span class="label">Decode</span>
      <span class="badge {decodeBadge[d.status]}">{decodeLabels[d.status]}</span>
      {#if via(d)}<span class="muted">{via(d)}</span>{/if}
    </p>
  {/if}
{/snippet}

<p class="muted">{buildLine(report)}</p>

{#each report.codecs as c (c.codec)}
  {@const down = unavailable(c.encoders)}
  <section>
    <h3>{name(c.codec)}</h3>
    {@render decode(decoders.get(c.codec))}
    {#if c.encoders.length === 0}
      <p class="muted">No encoder in this build.</p>
    {:else}
      {#each c.encoders.filter((e) => e.status !== "failed") as e (e.name)}
        <p class="line">
          <span class="label">Encode</span>
          <code>{e.name}</code>
          <span class="badge {e.status}">{labels[e.status]}</span>
        </p>
      {/each}
      {#if down.length > 0}
        <p class="line muted">
          <span class="label">Unavailable</span>
          <span>
            {#each down as g, i (g.reason)}
              {#if i > 0}; {/if}<span title={g.detail}>{g.names.join(", ")} ({g.reason})</span>
            {/each}
          </span>
        </p>
      {/if}
    {/if}
  </section>
{/each}

{#each decodeOnly as d (d.codec)}
  <section>
    <h3>{name(d.codec)}</h3>
    {@render decode(d)}
  </section>
{/each}

{#if report.devices.length > 0}
  <p class="line">
    <span class="label">Devices</span>
    {#if present.length > 0}<span class="muted">{present.join(", ")}</span>{/if}
    {#if missing.length > 0}<span class="missing">Missing: {missing.join(", ")}</span>{/if}
  </p>
{/if}

<style>
  h3 {
    margin: 1rem 0 0.3rem;
    font-size: 1rem;
  }
  .line {
    display: flex;
    gap: 0.6rem;
    align-items: baseline;
    flex-wrap: wrap;
    margin: 0 0 0.25rem;
  }
  .label {
    min-width: 5.5rem;
    color: var(--muted);
    font-size: 0.85rem;
  }
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .missing {
    color: var(--error);
    font-size: 0.85rem;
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
