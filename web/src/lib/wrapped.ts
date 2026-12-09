// Small pure helpers for the Wrapped page and its Home banner.

/** December is Wrapped season: Home promotes it all month. */
export const isWrappedSeason = (now: Date = new Date()): boolean => now.getMonth() === 11;

/** The header button text, e.g. "2026 Wrapped!". */
export const wrappedLabel = (now: Date = new Date()): string => `${now.getFullYear()} Wrapped!`;

/** "5 h 12 min", "42 min", or "0 min". */
export function listened(minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (h === 0) return `${m} min`;
  return m === 0 ? `${h} h` : `${h} h ${m} min`;
}

/** A square picture for an item, without needing its image tag. */
export const artUrl = (id: string, width = 240): string => `/api/v1/items/${id}/images/primary?maxWidth=${width}`;

const KIND_LABEL: Record<string, string> = { track: "Songs", movie: "Movies", episode: "Episodes", book: "Books finished", video: "Videos" };

/** The heading for one kind of play. */
export const kindLabel = (kind: string): string => KIND_LABEL[kind] ?? kind;
