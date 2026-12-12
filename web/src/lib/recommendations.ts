import type { Item, Recommendation } from "./api/client";

/** One title with everyone who recommended it, for a single card on Home. */
export interface RecommendedTitle {
  item: Item;
  /** Every recommendation behind the card; dismissing the card ends them all. */
  ids: string[];
  /** "From Sam" or "From Sam and Alex", with the note when one person sent it. */
  caption: string;
  /** The watch-together room, when the card is an invite. Opening it goes to the room. */
  partyId: string | undefined;
}

function joinNames(names: string[]): string {
  if (names.length <= 2) return names.join(" and ");
  return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

/** Folds recommendations of the same title into one card, keeping the order of the newest. */
export function groupRecommendations(recs: readonly Recommendation[]): RecommendedTitle[] {
  const byItem = new Map<string, Recommendation[]>();
  for (const r of recs) byItem.set(r.item.id, [...(byItem.get(r.item.id) ?? []), r]);
  return [...byItem.values()].map((group) => {
    const first = group[0] as Recommendation;
    const names = [...new Set(group.map((r) => r.from))];
    const note = group.length === 1 && first.note ? `: ${first.note}` : "";
    const invite = group.find((r) => r.partyId);
    const caption = invite ? `${invite.from} invited you to watch together` : `From ${joinNames(names)}${note}`;
    return { item: first.item, ids: group.map((r) => r.id), caption, partyId: invite?.partyId };
  });
}
