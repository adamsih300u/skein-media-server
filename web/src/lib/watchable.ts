import type { ItemKind } from "./api/client";

// "Watched" only means something for film and television, never for sound.
const WATCHABLE: ReadonlySet<ItemKind> = new Set<ItemKind>(["movie", "series", "season", "episode"]);

export const isWatchable = (kind: ItemKind): boolean => WATCHABLE.has(kind);
