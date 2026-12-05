import type { PlaybackPlan, PlaybackReason } from "../api/client";

/** One reason in plain words, e.g. "this browser can't decode hevc video". */
export function phrase(r: PlaybackReason): string {
  switch (r.part) {
    case "container":
      return r.value.includes(" in ") ? `${r.value.replace(" in ", " audio can't be stored in ")} files` : `${r.value} isn't a file format browsers play`;
    case "video":
      if (r.value === "none") return "the file has no video track";
      return r.value.endsWith(" in HLS") ? `${r.value.replace(" in HLS", "")} video can't go into HLS as it is` : `this browser can't decode ${r.value} video`;
    case "audio":
      return r.value === "another track" ? "you picked a different audio track" : `this browser can't play ${r.value} audio`;
    default:
      return `${r.part}: ${r.value}`;
  }
}

/** All reasons of a plan as one sentence fragment. */
export function because(plan: PlaybackPlan): string {
  return plan.reasons.map(phrase).join("; ");
}

/** Plain words for a plan the server can't deliver (no transcode role). */
export function explain(plan: PlaybackPlan): string {
  const why = because(plan);
  return `${why ? `${why[0]!.toUpperCase()}${why.slice(1)}, and ` : "This browser can't play this file as it is, and "}this server isn't set up to convert it.`;
}

/** What the server is doing for a non-direct plan: copied or converted, per stream. */
export function summarize(plan: PlaybackPlan): string {
  const part = (name: string, action: PlaybackPlan["video"]): string | null =>
    action === "copy" ? `${name} copied` : action === "encode" ? `${name} converted` : null;
  return [part("video", plan.video), part("audio", plan.audio)].filter((s) => s !== null).join(", ");
}
