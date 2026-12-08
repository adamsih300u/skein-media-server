// The edit form's state. A field is saved only if it was already an edit or
// the admin changed it, so untouched fields keep following files and providers.
import type { ItemEdit, ItemEditor } from "./api/client";

export type EditField = keyof ItemEdit;

export const EDIT_FIELDS: readonly { key: EditField; label: string; long?: true }[] = [
  { key: "name", label: "Title" },
  { key: "sortName", label: "Sort title" },
  { key: "year", label: "Year" },
  { key: "premiered", label: "Premiered (YYYY-MM-DD)" },
  { key: "overview", label: "Synopsis", long: true },
  { key: "tagline", label: "Tagline" },
  { key: "genres", label: "Genres (comma separated)" },
  { key: "studio", label: "Studio" },
  { key: "contentRating", label: "Age rating" },
  { key: "rating", label: "Score (0 to 10)" },
];

export type Draft = Record<EditField, string>;

export function toText(value: ItemEdit[EditField]): string {
  if (value === undefined) return "";
  return Array.isArray(value) ? value.join(", ") : String(value);
}

export function toDraft(editor: ItemEditor): Draft {
  return Object.fromEntries(EDIT_FIELDS.map(({ key }) => [key, toText(editor.current[key])])) as Draft;
}

/** The body to save. `reset` fields go back to the files and providers. */
export function toEdit(editor: ItemEditor, draft: Draft, reset: ReadonlySet<EditField>): ItemEdit {
  const out: ItemEdit = {};
  for (const { key } of EDIT_FIELDS) {
    const text = draft[key].trim();
    const changed = text !== toText(editor.current[key]).trim();
    if (reset.has(key) || !(changed || editor.edited[key] !== undefined)) continue;
    if (key === "genres") out.genres = text.split(",").map((g) => g.trim()).filter(Boolean);
    else if (key === "year") {
      if (text) out.year = Number(text);
    } else if (key === "rating") out.rating = Number(text || 0);
    else if (key === "name" || key === "sortName") {
      if (text) out[key] = text;
    } else out[key] = text;
  }
  return out;
}
