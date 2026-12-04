import type { PlaybackPlan } from "../api/client";

/** Plain words for a plan that isn't direct play. */
export function explain(plan: PlaybackPlan): string {
  const why = plan.reasons.map((r) => (r.part === "container" ? `the ${r.value} file format` : `${r.part} (${r.value})`));
  const list = why.length > 0 ? why.join(" and ") : "this file";
  return plan.mode === "transcode"
    ? `This browser can't play ${list} directly. Converting video on the fly isn't available in Skein yet.`
    : `This browser can't play ${list} as it is. Repackaging the file on the fly isn't available in Skein yet.`;
}
