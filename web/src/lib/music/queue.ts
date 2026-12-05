// Queue ordering: pure functions, so the rules are testable without audio.
export type Repeat = "off" | "all" | "one";

export interface QueueEntry {
  /** Unique within the queue, so the same track may be queued twice. */
  key: string;
  id: string;
  kind: "track" | "station";
  title: string;
  /** Artist and album, or the station's tags. */
  line?: string;
  durationMs?: number;
  /** Whose cover to show: the album for a track, the station for itself. */
  art?: { id: string; imageTags?: Record<string, string> };
}

/** Where playback goes after the entry at `i` ends on its own; null means stop. */
export function nextIndex(i: number, length: number, repeat: Repeat): number | null {
  if (length === 0) return null;
  if (repeat === "one") return i;
  if (i + 1 < length) return i + 1;
  return repeat === "all" ? 0 : null;
}

/** Where the Next button goes; it never repeats the same entry. */
export function skipIndex(i: number, length: number, repeat: Repeat): number | null {
  return nextIndex(i, length, repeat === "one" ? "all" : repeat);
}

/** The entries after `index`, in random order; the ones up to it stay put. */
export function shuffleAfter<T>(items: readonly T[], index: number, random: () => number = Math.random): T[] {
  const head = items.slice(0, index + 1);
  const tail = items.slice(index + 1);
  for (let i = tail.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [tail[i], tail[j]] = [tail[j] as T, tail[i] as T];
  }
  return [...head, ...tail];
}

let counter = 0;

/** A key no other entry has, even for the same id queued twice. */
export function entryKey(id: string): string {
  counter += 1;
  return `${id}:${counter}`;
}
