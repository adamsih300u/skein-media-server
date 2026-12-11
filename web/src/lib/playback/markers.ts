import type { Markers } from "../api/client";

/** Where to jump when the position is inside the intro, or undefined. `seconds` is the position in the video. */
export function introAt(intro: Markers["intro"], seconds: number): { endSeconds: number } | undefined {
  if (!intro) return undefined;
  const ms = seconds * 1000;
  return ms >= intro.startMs && ms < intro.endMs ? { endSeconds: intro.endMs / 1000 } : undefined;
}

/** True once the position is inside the credits, or past their start. */
export function inCredits(credits: Markers["credits"], seconds: number): boolean {
  return credits !== undefined && seconds * 1000 >= credits.startMs;
}
