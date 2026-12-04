import type { Extra, ExtraKind } from "./api/client";

/** Section headings, one per kind. The Record type makes a new kind a compile error until it is named. */
export const extraHeading: Record<ExtraKind, string> = {
  trailer: "Trailers",
  behindthescenes: "Behind the scenes",
  deletedscene: "Deleted scenes",
  featurette: "Featurettes",
  interview: "Interviews",
  scene: "Scenes",
  short: "Shorts",
  clip: "Clips",
  other: "Other extras",
};

export interface ExtraGroup {
  kind: ExtraKind;
  heading: string;
  items: Extra[];
}

/** Groups extras by kind, keeping the server's order (trailers first). */
export function groupExtras(list: Extra[]): ExtraGroup[] {
  const groups = new Map<ExtraKind, ExtraGroup>();
  for (const x of list) {
    const g = groups.get(x.kind) ?? { kind: x.kind, heading: extraHeading[x.kind], items: [] };
    g.items.push(x);
    groups.set(x.kind, g);
  }
  return [...groups.values()];
}
