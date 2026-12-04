// Image URLs for the native image endpoint. URLs carry the image tag, so the
// server marks them immutable and the browser caches them for good; a
// replaced image gets a new tag and a new URL.
import type { ImageKind } from "./api/client";

interface HasImages {
  id: string;
  imageTags?: Record<string, string>;
}

/** The tag of an item's image of this kind, if it has one. */
export function imageTag(item: HasImages, kind: ImageKind): string | undefined {
  return item.imageTags?.[kind];
}

export function imageUrl(item: HasImages, kind: ImageKind, maxWidth: number): string | undefined {
  const tag = imageTag(item, kind);
  if (!tag) return undefined;
  const q = new URLSearchParams({ maxWidth: String(maxWidth), tag });
  return `/api/v1/items/${item.id}/images/${kind}?${q.toString()}`;
}

/** A srcset of the given widths, e.g. [180, 360] for 1x and 2x posters. */
export function imageSrcset(item: HasImages, kind: ImageKind, widths: number[]): string | undefined {
  if (!imageTag(item, kind)) return undefined;
  return widths.map((w) => `${imageUrl(item, kind, w)} ${w}w`).join(", ");
}
