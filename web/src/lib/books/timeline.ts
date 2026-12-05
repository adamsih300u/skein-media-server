// A book is one timeline over many files. These helpers turn a position in the
// whole book into a file and an offset inside it, and find the chapter there.

export interface Span {
  durationMs: number;
}

export interface Located {
  index: number;
  /** Milliseconds into that file. */
  offsetMs: number;
}

/** Where each file starts, counted from the start of the book. */
export function starts(parts: readonly Span[]): number[] {
  let at = 0;
  return parts.map((p) => {
    const start = at;
    at += p.durationMs;
    return start;
  });
}

export const total = (parts: readonly Span[]): number => parts.reduce((n, p) => n + p.durationMs, 0);

/** The file holding `ms`, which is clamped into the book. */
export function locate(parts: readonly Span[], ms: number): Located {
  const begin = starts(parts);
  const at = Math.min(Math.max(ms, 0), Math.max(total(parts) - 1, 0));
  const index = Math.max(lastAtOrBefore(begin, at), 0);
  return { index, offsetMs: at - (begin[index] ?? 0) };
}

/** The chapter playing at `ms`: the last one that has started, or -1 before the first. */
export function chapterAt(chapters: readonly { startMs: number }[], ms: number): number {
  return lastAtOrBefore(
    chapters.map((c) => c.startMs),
    ms,
  );
}

/** The index of the last value that is at most `limit`, or -1. Values ascend. */
function lastAtOrBefore(values: readonly number[], limit: number): number {
  let found = -1;
  for (const [i, v] of values.entries()) {
    if (v > limit) break;
    found = i;
  }
  return found;
}

export const SPEEDS = [0.8, 1, 1.2, 1.5, 1.75, 2] as const;

/** The speed a click moves to; an unknown speed starts over at the first. */
export function nextSpeed(rate: number): number {
  const i = SPEEDS.findIndex((s) => s === rate);
  return SPEEDS[(i + 1) % SPEEDS.length] ?? 1;
}

/** Sleep timer choices in minutes; 0 is off. */
export const SLEEP_MINUTES = [0, 15, 30, 45, 60] as const;

export function nextSleep(minutes: number): number {
  const i = SLEEP_MINUTES.findIndex((m) => m === minutes);
  return SLEEP_MINUTES[(i + 1) % SLEEP_MINUTES.length] ?? 0;
}
