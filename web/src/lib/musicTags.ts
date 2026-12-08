// The tag form's state: only what the admin changed is written to files.
import type { MusicTagEdit } from "./api/client";

export type TagField = Exclude<keyof MusicTagEdit, "compilation">;

export const TAG_FIELDS: readonly { key: TagField; label: string; trackOnly?: true }[] = [
  { key: "title", label: "Title", trackOnly: true },
  { key: "artist", label: "Artist", trackOnly: true },
  { key: "album", label: "Album" },
  { key: "titleSort", label: "Sort title", trackOnly: true },
  { key: "albumSort", label: "Sort album" },
  { key: "albumArtist", label: "Album artist" },
  { key: "trackNumber", label: "Track number", trackOnly: true },
  { key: "discNumber", label: "Disc number", trackOnly: true },
  { key: "year", label: "Year" },
  { key: "genres", label: "Genres (comma separated)" },
];

// Emptying one of these removes the tag; other fields are left alone.
const CLEARABLE: ReadonlySet<TagField> = new Set(["titleSort", "albumSort"]);

const NUMBERS: ReadonlySet<TagField> = new Set(["trackNumber", "discNumber", "year"]);

export type TagDraft = Record<TagField, string> & { compilation: boolean };

const text = (v: MusicTagEdit[TagField]): string => (v === undefined ? "" : Array.isArray(v) ? v.join(", ") : String(v));

export function tagDraft(current: MusicTagEdit): TagDraft {
  const fields = Object.fromEntries(TAG_FIELDS.map(({ key }) => [key, text(current[key])])) as Record<TagField, string>;
  return { ...fields, compilation: current.compilation ?? false };
}

export function tagChanges(current: MusicTagEdit, draft: TagDraft): MusicTagEdit {
  const out: MusicTagEdit = {};
  for (const { key } of TAG_FIELDS) {
    const value = draft[key].trim();
    if (value === text(current[key]).trim()) continue;
    if (key === "genres") out.genres = value.split(",").map((g) => g.trim()).filter(Boolean);
    else if (NUMBERS.has(key)) {
      if (value) Object.assign(out, { [key]: Number(value) });
    } else if (value || CLEARABLE.has(key)) Object.assign(out, { [key]: value });
  }
  if (draft.compilation !== (current.compilation ?? false)) out.compilation = draft.compilation;
  return out;
}
