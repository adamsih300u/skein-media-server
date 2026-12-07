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

/** Time until the queue runs out: the rest of the playing entry, then everything after it. */
export function queueLeftMs(queue: readonly QueueEntry[], index: number, currentLeftMs: number): number {
  return queue.slice(index + 1).reduce((n, e) => n + (e.durationMs ?? 0), Math.max(currentLeftMs, 0));
}

/** Whether the queue has a knowable end: no repeat, no live radio, every length known. */
export function queueEnds(queue: readonly QueueEntry[], index: number, repeat: Repeat): boolean {
  return index >= 0 && repeat === "off" && queue.slice(index).every((e) => e.kind !== "station" && !!e.durationMs);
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

export interface Edited<T> {
  items: T[];
  /** Where the playing entry is afterwards. */
  index: number;
}

/** Moves one entry; the playing entry (at `index`) stays the same one. */
export function moveEntry<T>(items: readonly T[], from: number, to: number, index: number): Edited<T> {
  const t = Math.min(Math.max(to, 0), items.length - 1);
  if (from === t || from < 0 || from >= items.length) return { items: [...items], index };
  const out = [...items];
  out.splice(t, 0, ...out.splice(from, 1));
  const at = index === from ? t : index > from && index <= t ? index - 1 : index < from && index >= t ? index + 1 : index;
  return { items: out, index: at };
}

/** Drops one entry. When it is the playing one, `index` is left pointing at whatever follows it. */
export function removeEntry<T>(items: readonly T[], at: number, index: number): Edited<T> {
  if (at < 0 || at >= items.length) return { items: [...items], index };
  const out = items.filter((_, i) => i !== at);
  return { items: out, index: at < index ? index - 1 : index };
}

/** Puts entries right after the playing one. */
export function insertAfter<T>(items: readonly T[], index: number, added: readonly T[]): T[] {
  return [...items.slice(0, index + 1), ...added, ...items.slice(index + 1)];
}

let counter = 0;

/** A key no other entry has, even for the same id queued twice. */
export function entryKey(id: string): string {
  counter += 1;
  return `${id}:${counter}`;
}
