import type { Chapter } from "../api/client";

/** Jump length of the skip buttons and the J / L keys. */
export const SKIP_SECONDS = 10;

/** Moves the playhead by `delta` seconds, staying inside the file. */
export function skip(video: HTMLVideoElement, delta: number): void {
  const end = Number.isFinite(video.duration) ? video.duration : Infinity;
  video.currentTime = Math.min(Math.max(0, video.currentTime + delta), end);
}

// Pressing "previous" just after a chapter starts means the one before it.
const RESTART_WINDOW = 3;

/** Where "previous chapter" goes from `now`, or null with no chapters. */
export function previousChapter(chapters: Chapter[], now: number): number | null {
  const starts = chapters.map((c) => c.startMs / 1000).filter((s) => s < now - RESTART_WINDOW);
  return chapters.length === 0 ? null : (starts.at(-1) ?? 0);
}

/** Where "next chapter" goes from `now`, or null after the last one. */
export function nextChapter(chapters: Chapter[], now: number): number | null {
  const next = chapters.find((c) => c.startMs / 1000 > now + 0.5);
  return next ? next.startMs / 1000 : null;
}
