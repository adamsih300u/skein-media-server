// Decides what to tell the server about playback, and when. Pure, so the
// rules are tested without a browser.
import type { NowPlayingReport } from "./api/client";

export const BEAT_MS = 10_000;

export interface Sent {
  report: NowPlayingReport;
  at: number;
}

export type Beat = { send: NowPlayingReport } | { stop: string } | null;

/** Of everything loaded, the one to report: something playing beats something paused. */
export function pick(loaded: readonly NowPlayingReport[]): NowPlayingReport | undefined {
  return loaded.find((r) => !r.paused) ?? loaded[0];
}

/** Report at once on a new title or a pause, else every BEAT_MS; say when it's gone. */
export function beat(sent: Sent | undefined, current: NowPlayingReport | undefined, now: number): Beat {
  if (!current) return sent ? { stop: sent.report.id } : null;
  const same = sent && sent.report.id === current.id && sent.report.paused === current.paused;
  return same && now - sent.at < BEAT_MS ? null : { send: current };
}
