// The viewer's volume, kept in this browser so every title starts as the last
// one ended.
const KEY = "skein.volume";

export interface Volume {
  level: number;
  muted: boolean;
}

export function loadVolume(): Volume | null {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(KEY) ?? "null");
    if (typeof v !== "object" || v === null) return null;
    const { level, muted } = v as Partial<Volume>;
    if (typeof level !== "number" || !(level >= 0 && level <= 1)) return null;
    return { level, muted: muted === true };
  } catch {
    return null; // storage blocked or unreadable: play at the default
  }
}

const watchers = new Set<(v: Volume) => void>();

/** Hear about every volume change made by any player on this page. */
export function watchVolume(fn: (v: Volume) => void): void {
  watchers.add(fn);
}

export function saveVolume(v: Volume): void {
  for (const fn of watchers) fn(v);
  try {
    localStorage.setItem(KEY, JSON.stringify(v));
  } catch {
    /* storage full or blocked: the volume just isn't kept */
  }
}
