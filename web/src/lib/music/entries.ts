// Queue entries from the things the API returns.
import type { Item, Station } from "../api/client";
import { entryKey, type QueueEntry } from "./queue";

type Art = QueueEntry["art"];

/** A track as a queue entry. `line` is its artist and album; `art` is the cover to show. */
export function trackEntry(item: Item, line: string, art?: Art): QueueEntry {
  return {
    key: entryKey(item.id),
    id: item.id,
    kind: "track",
    title: item.name,
    line,
    ...(item.durationMs ? { durationMs: item.durationMs } : {}),
    ...(art ? { art } : item.imageTags ? { art: { id: item.id, imageTags: item.imageTags } } : {}),
  };
}

export function stationEntry(s: Station): QueueEntry {
  return { key: entryKey(s.id), id: s.id, kind: "station", title: s.name, line: s.tags.join(", ") || "Internet radio" };
}
