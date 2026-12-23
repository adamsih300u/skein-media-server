<script lang="ts">
  import type { ConvertJob } from "../../api/client";
  import { removeConvertJob, retryConvertJob, topConvertJob } from "../../api/endpoints";
  import { bytes } from "../../format";
  import { failedParts, isQuiet, runningParts } from "./activity";
  import ConvertLog from "./ConvertLog.svelte";
  import { jobTitle } from "./queueTitle";

  let { job, now, act }: { job: ConvertJob; now: number; act: (run: () => Promise<void>) => Promise<void> } = $props();
  let logOpen = $state(false);

  const stateLabels: Record<ConvertJob["state"], string> = {
    queued: "Waiting",
    running: "Converting",
    done: "Done",
    failed: "Failed",
    matched: "Already matches",
  };

  function detail(j: ConvertJob): string {
    if (j.state === "running") return runningParts(j, now).join(" · ");
    if (j.state === "failed") return failedParts(j).join(" · ");
    if (j.state === "done" && j.sourceSize > 0) return `${bytes(j.sourceSize)} to ${bytes(j.resultSize)}`;
    return stateLabels[j.state];
  }
</script>

<li>
  <span>
    <strong>{jobTitle(job)}</strong>
    <small class:bad={job.state === "failed" || isQuiet(job, now)}>{job.profileName} · {detail(job)}</small>
    {#if isQuiet(job, now)}<small class="bad">No report for over 10 minutes. Open the log.</small>{/if}
    {#if logOpen}<ConvertLog id={job.id} live={job.state === "running"} />{/if}
  </span>
  {#if job.attempt}<button class="link" onclick={() => (logOpen = !logOpen)}>{logOpen ? "Hide log" : "Log"}</button>{/if}
  {#if job.state === "queued"}<button class="link" onclick={() => void act(() => topConvertJob(job.id))}>Move to top</button>{/if}
  {#if job.state === "failed"}<button class="link" onclick={() => void act(() => retryConvertJob(job.id))}>Retry</button>{/if}
  {#if job.state !== "running"}<button class="link" onclick={() => void act(() => removeConvertJob(job.id))}>Remove</button>{/if}
</li>

<style>
  li {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }
  span {
    flex: 1;
    min-width: 0;
    display: grid;
  }
  strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small {
    color: var(--muted);
    font-size: 0.85rem;
  }
  .bad {
    color: var(--error);
  }
</style>
