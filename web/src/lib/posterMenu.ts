import type { Item, UserData } from "./api/client";
import { setFavorite, setPlayed } from "./api/endpoints";
import type { MenuItem } from "./components/ContextMenu.svelte";
import { isWatchable } from "./watchable";

const FOLDERS = new Set<Item["kind"]>(["series", "season"]);

/**
 * The right-click and long-press menu on a poster. `apply` runs a change and
 * keeps the new user data. A series or season changes every episode, because
 * the server fans the call out.
 */
export function posterEntries(item: Item, data: UserData | undefined, apply: (change: Promise<UserData>) => Promise<void>): MenuItem[] {
  const entries: MenuItem[] = [];
  if (isWatchable(item.kind)) {
    const played = data?.played ?? false;
    const label = played ? "Mark unwatched" : FOLDERS.has(item.kind) ? "Mark all watched" : "Mark watched";
    entries.push({ label, run: () => apply(setPlayed(item.id, !played)) });
  }
  const favorite = data?.isFavorite ?? false;
  entries.push({ label: favorite ? "Remove from favorites" : "Add to favorites", run: () => apply(setFavorite(item.id, !favorite)) });
  return entries;
}
