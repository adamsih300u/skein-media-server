// The slideshow clock as pure functions, so timing is testable without a browser.

export interface StoryState {
  readonly index: number;
  /** Milliseconds spent on the current slide. */
  readonly elapsed: number;
  /** The last slide has run its course. */
  readonly done: boolean;
}

export const start: StoryState = { index: 0, elapsed: 0, done: false };

/** Moves time forward. The caller skips ticks while paused. */
export function tick(s: StoryState, dt: number, durations: readonly number[]): StoryState {
  if (s.done || durations.length === 0) return s;
  const elapsed = s.elapsed + dt;
  const length = durations[s.index] ?? 0;
  if (elapsed < length) return { ...s, elapsed };
  return next(s, durations.length);
}

/** Jumps to the next slide; past the last one the story is done. */
export function next(s: StoryState, count: number): StoryState {
  if (s.index + 1 >= count) return { index: Math.max(0, count - 1), elapsed: 0, done: true };
  return { index: s.index + 1, elapsed: 0, done: false };
}

/** Restarts a slide that is well under way, otherwise steps back one. */
export function prev(s: StoryState): StoryState {
  if (s.done || s.elapsed > 1000 || s.index === 0) return { index: s.index, elapsed: 0, done: false };
  return { index: s.index - 1, elapsed: 0, done: false };
}

/** How full progress bar `i` is, from 0 to 1. */
export function fill(s: StoryState, i: number, durations: readonly number[]): number {
  if (i < s.index || s.done) return 1;
  if (i > s.index) return 0;
  const length = durations[i] ?? 1;
  return Math.min(1, s.elapsed / length);
}
