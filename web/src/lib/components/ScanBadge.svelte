<script lang="ts">
  import type { Library } from "../api/client";

  interface Props {
    scan: Library["scan"];
  }
  const { scan }: Props = $props();
</script>

{#if scan?.state === "queued"}
  <span class="badge">Scan queued</span>
{:else if scan?.state === "running"}
  <span class="badge live">Scanning · {scan.filesProbed}/{scan.filesSeen || "?"}</span>
{:else if scan?.state === "failed"}
  <span class="badge bad" title={scan.error}>Scan failed</span>
{/if}

<style>
  .badge {
    font-size: 0.75rem;
    color: var(--muted);
  }
  .live {
    color: var(--accent);
  }
  .bad {
    color: var(--error);
  }
</style>
