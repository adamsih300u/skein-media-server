import type { Item, ItemDetail } from "./api/client";

export function duration(ms: number | undefined): string {
  if (!ms) return "";
  const min = Math.round(ms / 60000);
  const h = Math.floor(min / 60);
  return h > 0 ? `${h}h ${min % 60}m` : `${min}m`;
}

export function resolution(width?: number, height?: number): string {
  if (!width || !height) return "";
  if (width >= 3800) return "4K";
  if (width >= 1900) return "1080p";
  if (width >= 1200) return "720p";
  return "SD";
}

/** Main line under a poster: an episode in a Latest row is led by its show. */
export function title(item: Item): string {
  return item.kind === "episode" && item.seriesName ? item.seriesName : item.name;
}

/** Secondary line under a poster or row title. */
export function subtitle(item: Item, withYear = false): string {
  switch (item.kind) {
    case "album":
    case "book": {
      // Whose it is matters more than when; the year joins it when sorting by year.
      const year = item.year && (withYear || !item.artistName) ? String(item.year) : "";
      return [item.artistName, year].filter(Boolean).join(" · ");
    }
    case "episode":
      return item.seriesName ? `${episodeCode(item)} · ${item.name}` : episodeCode(item);
    case "series":
    case "season":
      if (item.newCount) return `${item.newCount} new episode${item.newCount === 1 ? "" : "s"}`;
      return item.childCount !== undefined ? plural(item.childCount, childNoun(item)) : "";
    default:
      return item.year ? String(item.year) : "";
  }
}

/** "S01E02", or the air date ("2017-03-06") for an episode named by date (ADR 0084). */
/** What an episode code needs. A queue job passes its own season and episode fields. */
export interface EpisodeNumbers {
  parentIndexNumber?: number | undefined;
  indexNumber?: number | undefined;
  airDate?: string | undefined;
}

export function episodeCode(item: EpisodeNumbers): string {
  const s = item.parentIndexNumber;
  const e = item.indexNumber;
  if (e === undefined) return item.airDate ?? "";
  if (s === undefined) return "";
  return `S${pad(s)}E${pad(e)}`;
}

export function bytes(n: number | undefined): string {
  if (!n) return "";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024;
    i++;
  }
  return `${n.toFixed(i > 1 ? 1 : 0)} ${units[i]}`;
}

const childNoun = (item: Item): string => (item.kind === "series" ? "season" : "episode");
const plural = (n: number, noun: string): string => `${n} ${noun}${n === 1 ? "" : "s"}`;
const pad = (n: number): string => String(n).padStart(2, "0");

/** A playback position: 1:05:09 or 4:30. */
export function clock(ms: number): string {
  const s = Number.isFinite(ms) && ms > 0 ? Math.floor(ms / 1000) : 0;
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  return h > 0 ? `${h}:${pad(m)}:${pad(s % 60)}` : `${m}:${pad(s % 60)}`;
}

/** The Details heading: one file shows its container and size, several show the file count and the total. */
export function detailsSummary(item: Pick<ItemDetail, "container" | "sizeBytes" | "versions">): string {
  const files = item.versions ?? [];
  if (files.length > 1) {
    const total = files.reduce((sum, f) => sum + (f.sizeBytes ?? 0), 0);
    return ["Details", `${files.length} files`, bytes(total)].filter(Boolean).join(" · ");
  }
  return ["Details", item.container?.toUpperCase(), bytes(item.sizeBytes)].filter(Boolean).join(" · ");
}
