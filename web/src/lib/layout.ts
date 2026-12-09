import type { LibraryLayout } from "./api/client";

/** Moves the entry at `index` by `delta` places, staying inside the list. */
export function move(list: readonly LibraryLayout[], index: number, delta: -1 | 1): LibraryLayout[] {
  const to = index + delta;
  if (index < 0 || index >= list.length || to < 0 || to >= list.length) return [...list];
  const out = [...list];
  const [item] = out.splice(index, 1);
  if (item) out.splice(to, 0, item);
  return out;
}
