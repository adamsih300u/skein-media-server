// "Ends at" times, on this device's clock. The iPhone's copy of the rule is
// SkeinKit's EndTime; their tests use the same cases.

/** The clock time that is `remainingMs` from now; "" when there is nothing to say. */
export function endsAt(remainingMs: number, now: number, locale?: string, timeZone?: string): string {
  if (!Number.isFinite(remainingMs) || remainingMs <= 0) return "";
  return timeOfDay(now + remainingMs, locale, timeZone);
}

/** A time of day as this device writes it: 9:05 PM or 21:05. */
export function timeOfDay(at: number, locale?: string, timeZone?: string): string {
  return new Date(at).toLocaleTimeString(locale, { timeStyle: "short", ...(timeZone ? { timeZone } : {}) });
}
