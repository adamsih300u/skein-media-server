import type { Extra, ExtraKind } from "./api/client";

export interface ExtraGroup {
  kind: ExtraKind;
  heading: string;
  items: Extra[];
}

/** Groups extras by kind, keeping the server's order (trailers first) and headings. */
export function groupExtras(list: Extra[]): ExtraGroup[] {
  const groups = new Map<ExtraKind, ExtraGroup>();
  for (const x of list) {
    const g = groups.get(x.kind) ?? { kind: x.kind, heading: x.heading, items: [] };
    g.items.push(x);
    groups.set(x.kind, g);
  }
  return [...groups.values()];
}
