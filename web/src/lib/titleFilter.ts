// What the Genre panel can narrow a list to (ADR 0093). The choice lives in the
// page address, so Back from a title returns to the same short list.
import type { ItemFilters } from "./api/client";

export interface TitleFilter {
  genre?: string;
  collectionId?: string;
}

/** One line of the panel. */
export interface FilterEntry {
  label: string;
  count: number;
  filter: TitleFilter;
}

/** Reads the choice from a page address. */
export function readFilter(params: URLSearchParams): TitleFilter {
  const genre = params.get("genre");
  if (genre) return { genre };
  const collectionId = params.get("collection");
  return collectionId ? { collectionId } : {};
}

/** The address of `path` with the choice added. */
export function filterPath(path: string, filter: TitleFilter): string {
  if (filter.genre) return `${path}?genre=${encodeURIComponent(filter.genre)}`;
  if (filter.collectionId) return `${path}?collection=${encodeURIComponent(filter.collectionId)}`;
  return path;
}

export const sameFilter = (a: TitleFilter, b: TitleFilter): boolean =>
  a.genre === b.genre && a.collectionId === b.collectionId;

export const genreEntries = (f: ItemFilters): FilterEntry[] =>
  f.genres.map((g) => ({ label: g.name, count: g.count, filter: { genre: g.name } }));

export const collectionEntries = (f: ItemFilters): FilterEntry[] =>
  f.collections.map((c) => ({ label: c.name, count: c.count, filter: { collectionId: c.id } }));
