import type { PlaybackPlan } from "../api/client";

/** All reasons of a plan as one sentence fragment. */
export function because(plan: PlaybackPlan): string {
  return plan.reasons.map((r) => r.text).join("; ");
}

/** Plain words for a plan the server can't deliver (no transcode role). */
export function explain(plan: PlaybackPlan): string {
  const why = because(plan);
  return `${why ? `${why[0]!.toUpperCase()}${why.slice(1)}, and ` : "This device can't play this file as it is, and "}this server isn't set up to convert it.`;
}
