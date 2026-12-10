import type { Playlist } from "../api/client";
import type { MenuItem } from "../components/ContextMenu.svelte";

/** What a track's menu can do. `remove` is set only for a playlist you can edit. */
export interface TrackActions {
  playNext: () => void;
  enqueue: () => void;
  choosePlaylist: () => void | Promise<void>;
  remove?: (() => void) | undefined;
}

/** The track menu, in one fixed order. */
export function trackItems(a: TrackActions): MenuItem[] {
  const items: MenuItem[] = [
    { label: "Play next", run: a.playNext },
    { label: "Add to queue", run: a.enqueue },
    { label: "Add to playlist…", run: a.choosePlaylist },
  ];
  if (a.remove) items.push({ label: "Remove from playlist", run: a.remove, divider: true });
  return items;
}

/** Your editable playlists, then "New playlist…". Equal names get a number, because menu entries are keyed by label. */
export function playlistItems(lists: readonly Playlist[], pick: (p: Playlist) => void | Promise<void>, create: () => void): MenuItem[] {
  const seen = new Map<string, number>();
  const items = lists.map((p): MenuItem => {
    const n = (seen.get(p.name) ?? 0) + 1;
    seen.set(p.name, n);
    return { label: n > 1 ? `${p.name} (${n})` : p.name, run: () => pick(p) };
  });
  items.push({ label: "New playlist…", run: create, divider: items.length > 0 });
  return items;
}
