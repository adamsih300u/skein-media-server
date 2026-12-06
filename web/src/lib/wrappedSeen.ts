// Remembers, per user and year, that the Wrapped story has been watched, so
// Home can stop promoting it. The header button stays either way.
export interface KeyValueStore {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

const keyFor = (userId: string): string => `skein.wrapped.seen.${userId}`;

export const hasSeenWrapped = (store: KeyValueStore, userId: string, year: number): boolean =>
  store.getItem(keyFor(userId)) === String(year);

export function markWrappedSeen(store: KeyValueStore, userId: string, year: number): void {
  store.setItem(keyFor(userId), String(year));
}
