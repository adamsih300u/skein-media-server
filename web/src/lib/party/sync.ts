// How a video follows a watch-together room, and when it speaks for itself.
// Pure functions: the room's state in, a decision out.
import type { PartyState } from "../api/client";

/** A member this far from the room is moved to it. */
export const DRIFT_SECONDS = 1;
/** A jump this far from where the room is counts as the viewer seeking. */
export const SEEK_SECONDS = 1.5;

export interface VideoState {
  paused: boolean;
  time: number;
}

/** Where the room is right now. */
export interface Target {
  playing: boolean;
  seconds: number;
}

export type PartyAction = "play" | "pause" | "seek";

export interface Intent {
  action: PartyAction;
  seconds: number;
}

/** The room's position now: as of the state's sending, plus the time since it arrived. */
export function targetNow(state: Pick<PartyState, "playing" | "positionMs">, receivedAt: number, now: number): Target {
  const since = state.playing ? Math.max(now - receivedAt, 0) : 0;
  return { playing: state.playing, seconds: (state.positionMs + since) / 1000 };
}

/** What the video must do to match the room; empty when it already does. */
export function reconcile(v: VideoState, t: Target): { play?: true; pause?: true; seekTo?: number } {
  const fix: { play?: true; pause?: true; seekTo?: number } = {};
  if (t.playing && v.paused) fix.play = true;
  if (!t.playing && !v.paused) fix.pause = true;
  if (Math.abs(v.time - t.seconds) > DRIFT_SECONDS) fix.seekTo = t.seconds;
  return fix;
}

/**
 * What the viewer just did that the room does not know yet. A change the room
 * itself caused matches the room, so it is never sent back.
 */
export function localIntent(v: VideoState, t: Target): Intent | null {
  if (v.paused && t.playing) return { action: "pause", seconds: v.time };
  if (!v.paused && !t.playing) return { action: "play", seconds: v.time };
  if (Math.abs(v.time - t.seconds) > SEEK_SECONDS) return { action: "seek", seconds: v.time };
  return null;
}
