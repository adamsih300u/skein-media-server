// The ways an album or book grid can be ordered, remembered per browser.
import type { ItemKind, SortField } from "./api/client";

export interface SortChoice {
  field: SortField;
  label: string;
  desc: boolean;
}

export function sortChoices(kind: ItemKind): readonly SortChoice[] {
  return [
    { field: "name", label: "Title", desc: false },
    { field: "artist", label: kind === "book" ? "Author" : "Album artist", desc: false },
    { field: "year", label: "Newest release", desc: true },
    { field: "dateAdded", label: "Recently added", desc: true },
  ];
}

const key = (kind: ItemKind): string => `skein.sort.${kind}`;

export function loadSort(kind: ItemKind): SortChoice {
  const choices = sortChoices(kind);
  let saved: string | null = null;
  try {
    saved = localStorage.getItem(key(kind));
  } catch {
    /* storage blocked: start with the first */
  }
  return choices.find((c) => c.field === saved) ?? (choices[0] as SortChoice);
}

export function saveSort(kind: ItemKind, field: SortField): void {
  try {
    localStorage.setItem(key(kind), field);
  } catch {
    /* the choice just isn't kept */
  }
}
