// How long ago something happened, and the day it belongs to.

const dayStart = (d: Date): number => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();

/** Whole calendar days from then to now, in the viewer's timezone. */
const daysAgo = (then: Date, now: Date): number => Math.round((dayStart(now) - dayStart(then)) / 86_400_000);

/** A date without the year when it is this year. */
function date(then: Date, now: Date, weekday: boolean): string {
  return then.toLocaleDateString(undefined, {
    weekday: weekday ? "short" : undefined,
    month: "short",
    day: "numeric",
    year: then.getFullYear() === now.getFullYear() ? undefined : "numeric",
  });
}

/** A heading for a day of history: Today, Yesterday, Mon, Dec 7. */
export function dayLabel(iso: string, now = new Date()): string {
  const then = new Date(iso);
  const days = daysAgo(then, now);
  if (days <= 0) return "Today";
  return days === 1 ? "Yesterday" : date(then, now, true);
}

/** A short "when": Just now, 12 min ago, 3 h ago, Yesterday, Dec 3. */
export function ago(iso: string, now = new Date()): string {
  const then = new Date(iso);
  const min = Math.floor((now.getTime() - then.getTime()) / 60_000);
  if (min < 2) return "Just now";
  if (min < 60) return `${min} min ago`;
  const days = daysAgo(then, now);
  if (days <= 0) return `${Math.floor(min / 60)} h ago`;
  return days === 1 ? "Yesterday" : date(then, now, false);
}

export const timeOfDay = (iso: string): string =>
  new Date(iso).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
