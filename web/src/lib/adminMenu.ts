import type { ItemKind } from "./api/client";
import type { MenuItem } from "./components/ContextMenu.svelte";

/** What an admin does to one item. Both the item page and the poster menu list these. */
export interface AdminActions {
  edit: () => void;
  filterLanguage: () => void | Promise<void>;
  queueConversion: () => void | Promise<void>;
  autoConvert: () => void | Promise<void>;
  editTags: () => void;
}

const VIDEO: ReadonlySet<ItemKind> = new Set<ItemKind>(["movie", "episode", "series", "season"]);
const MUSIC: ReadonlySet<ItemKind> = new Set<ItemKind>(["album", "track"]);

export const isVideoKind = (kind: ItemKind): boolean => VIDEO.has(kind);
export const isMusicKind = (kind: ItemKind): boolean => MUSIC.has(kind);

/** The admin entries for an item of this kind, in menu order. */
export function adminEntries(kind: ItemKind, run: AdminActions): MenuItem[] {
  return [
    { label: "Edit details", run: run.edit },
    ...(isVideoKind(kind) ? [{ label: "Filter language", run: run.filterLanguage }] : []),
    ...(isVideoKind(kind) ? [{ label: "Add to conversion queue", run: run.queueConversion }] : []),
    ...(kind === "series" ? [{ label: "Convert new episodes", run: run.autoConvert }] : []),
    ...(isMusicKind(kind) ? [{ label: "Edit file tags", run: run.editTags }] : []),
  ];
}
