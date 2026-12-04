import type { PlaybackPlan } from "../api/client";

function reasons(plan: PlaybackPlan): string {
  const why = plan.reasons.map((r) => (r.part === "container" ? `the ${r.value} file format` : `${r.part} (${r.value})`));
  return why.length > 0 ? why.join(" and ") : "this file";
}

/** Plain words for a plan the server can't deliver (no transcode role). */
export function explain(plan: PlaybackPlan): string {
  return `This browser can't play ${reasons(plan)} as it is, and this server isn't set up to convert it.`;
}

/** What the server is doing for a non-direct plan: copied or converted, per stream. */
export function summarize(plan: PlaybackPlan): string {
  const part = (name: string, action: PlaybackPlan["video"]): string | null =>
    action === "copy" ? `${name} copied` : action === "encode" ? `${name} converted` : null;
  return [part("video", plan.video), part("audio", plan.audio)].filter((s) => s !== null).join(", ");
}
