import type { Item, UserData } from "./api/client";
import { setFavorite, setPlayed } from "./api/endpoints";
import type { MenuItem } from "./components/ContextMenu.svelte";
import { isWatchable } from "./watchable";

const FOLDERS = new Set<Item["kind"]>(["series", "season"]);

/** An entry a row adds to its posters' menu, such as "Remove from Continue watching". */
export interface RowAction {
  label: string;
  run: () => void | Promise<void>;
}

/**
 * The right-click and long-press menu on a poster. `apply` runs a change and
 * keeps the new user data. A series or season changes every episode, because
 * the server fans the call out. `action` is the row's own entry, listed last.
 */
export function posterEntries(
  item: Item,
  data: UserData | undefined,
  apply: (change: Promise<UserData>) => Promise<void>,
  action?: RowAction,
): MenuItem[] {
  const entries: MenuItem[] = [];
  if (isWatchable(item.kind)) {
    // Both entries are always listed: unwatched also clears the resume point of a half-watched title.
    const all = FOLDERS.has(item.kind) ? "all " : "";
    entries.push({ label: `Mark ${all}watched`, run: () => apply(setPlayed(item.id, true)) });
    entries.push({ label: `Mark ${all}unwatched`, run: () => apply(setPlayed(item.id, false)) });
  }
  const favorite = data?.isFavorite ?? false;
  entries.push({ label: favorite ? "Remove from favorites" : "Add to favorites", run: () => apply(setFavorite(item.id, !favorite)) });
  if (action) entries.push({ label: action.label, run: action.run });
  return entries;
}
