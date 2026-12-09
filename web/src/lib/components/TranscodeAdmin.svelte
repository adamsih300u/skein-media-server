<script lang="ts">
  import { getTranscodeReport } from "../api/endpoints";
  import EncoderReport from "./EncoderReport.svelte";

  const report = getTranscodeReport();
</script>

<h2>Encoders</h2>
{#await report}
  <p class="muted">Testing encoders…</p>
{:then r}
  <EncoderReport report={r} />
{:catch err}
  <p class="error">{err instanceof Error ? err.message : String(err)}</p>
{/await}

<style>
  .muted {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .error {
    color: var(--error);
  }
</style>
