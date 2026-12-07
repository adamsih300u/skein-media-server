import type { ItemKind } from "./api/client";

// Music and audiobook art is square, like a record sleeve; films and shows
// are tall. The iOS twin is ItemShape in SkeinCore.
const SQUARE: ReadonlySet<ItemKind> = new Set<ItemKind>(["artist", "album", "track", "author", "book", "part"]);

export const isSquare = (kind: ItemKind): boolean => SQUARE.has(kind);
