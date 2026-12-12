// Image URLs for the native image endpoint. URLs carry the image tag, so the
// server marks them immutable and the browser caches them for good; a
// replaced image gets a new tag and a new URL.
import type { ImageKind, Library } from "./api/client";

interface HasImages {
  id: string;
  imageTags?: Record<string, string>;
}

/** The tag of an item's image of this kind, if it has one. */
export function imageTag(item: HasImages, kind: ImageKind): string | undefined {
  return item.imageTags?.[kind];
}

function taggedUrl(id: string, kind: ImageKind, tag: string, maxWidth: number): string {
  const q = new URLSearchParams({ maxWidth: String(maxWidth), tag });
  return `/api/v1/items/${id}/images/${kind}?${q.toString()}`;
}

export function imageUrl(item: HasImages, kind: ImageKind, maxWidth: number): string | undefined {
  const tag = imageTag(item, kind);
  return tag ? taggedUrl(item.id, kind, tag, maxWidth) : undefined;
}

/** A library's tile picture. The server draws it; every client shows it as is. */
export function libraryImageUrl(lib: Pick<Library, "imageTag">, maxWidth: number): string {
  return `/api/v1/library-images/${lib.imageTag}?maxWidth=${maxWidth}`;
}

/** A person's photo, 500 px wide. The tag comes from PersonDetail.imageTag. */
export function personImageUrl(id: string, tag: string): string {
  return `/api/v1/people/${id}/image?tag=${encodeURIComponent(tag)}`;
}

/** A Continue watching card's picture. The server draws it 16:9; every client shows it as is. */
export function cardImageUrl(tag: string, maxWidth: number): string {
  return `/api/v1/card-images/${tag}?maxWidth=${maxWidth}`;
}

/** A srcset of the given widths, e.g. [180, 360] for 1x and 2x posters. */
export function imageSrcset(item: HasImages, kind: ImageKind, widths: number[]): string | undefined {
  if (!imageTag(item, kind)) return undefined;
  return widths.map((w) => `${imageUrl(item, kind, w)} ${w}w`).join(", ");
}
