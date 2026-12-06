// Reads what Audiobookshelf's own API returns (the signed-in user from
// /api/me and a library's items) into the request the import takes. Only the
// few fields needed are read, and anything else is ignored, so an Audiobookshelf
// upgrade that adds fields doesn't break it.
import type { AbsImport } from "../api/client";

type Obj = Record<string, unknown>;

const isObj = (v: unknown): v is Obj => typeof v === "object" && v !== null && !Array.isArray(v);
const list = (v: unknown): Obj[] => (Array.isArray(v) ? v.filter(isObj) : []);
const text = (v: unknown): string => (typeof v === "string" ? v : "");
const num = (v: unknown): number | undefined => (typeof v === "number" && Number.isFinite(v) ? v : undefined);

/** Parses JSON, or throws a message that names which file was wrong. */
function parse(raw: string, what: string): unknown {
  try {
    return JSON.parse(raw);
  } catch {
    throw new Error(`${what} is not valid JSON.`);
  }
}

/**
 * `me` is the JSON from Audiobookshelf's /api/me; `items` is the JSON from
 * /api/libraries/<id>/items?limit=0 (or several such files joined as an array).
 * Podcast episodes are skipped. Only books named in progress or bookmarks are kept.
 */
export function absImport(meJson: string, itemsJson: string): AbsImport {
  const me = parse(meJson, "The user file");
  const user = isObj(me) && isObj(me["user"]) ? me["user"] : me;
  if (!isObj(user) || !Array.isArray(user["mediaProgress"])) {
    throw new Error("The user file has no listening progress. Save the reply of /api/me.");
  }
  const found = parse(itemsJson, "The library file");
  const entries = Array.isArray(found) ? found : isObj(found) ? found["results"] : undefined;
  if (!Array.isArray(entries)) throw new Error("The library file has no items. Save the reply of /api/libraries/<id>/items.");

  const progress: NonNullable<AbsImport["progress"]> = [];
  for (const p of list(user["mediaProgress"])) {
    const id = text(p["libraryItemId"]);
    const at = num(p["currentTime"]);
    if (!id || at === undefined || p["episodeId"]) continue;
    const last = num(p["lastUpdate"]);
    progress.push({ itemId: id, currentTime: at, isFinished: p["isFinished"] === true, ...(last ? { lastUpdate: last } : {}) });
  }
  const bookmarks: NonNullable<AbsImport["bookmarks"]> = [];
  for (const b of list(user["bookmarks"])) {
    const id = text(b["libraryItemId"]);
    const time = num(b["time"]);
    if (id && time !== undefined) bookmarks.push({ itemId: id, time, title: text(b["title"]) });
  }

  const wanted = new Set([...progress.map((p) => p.itemId), ...bookmarks.map((b) => b.itemId)]);
  const paths: Record<string, string> = {};
  for (const it of list(entries)) {
    const id = text(it["id"]);
    const rel = text(it["relPath"]);
    if (wanted.has(id) && rel) paths[id] = rel;
  }
  return { paths, progress, bookmarks };
}
