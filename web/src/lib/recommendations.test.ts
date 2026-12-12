import { describe, expect, it } from "vitest";
import type { Item, Recommendation } from "./api/client";
import { groupRecommendations } from "./recommendations";

const item = { id: "i1", name: "Heat" } as Item;
const rec = (over: Partial<Recommendation>): Recommendation => ({
  id: "r1",
  from: "Ann",
  note: "",
  createdAt: "2026-12-11T00:00:00Z",
  item,
  ...over,
});

describe("groupRecommendations", () => {
  it("names everyone who sent a title", () => {
    const [card] = groupRecommendations([rec({ from: "Ann" }), rec({ id: "r2", from: "Bob" })]);
    expect(card?.caption).toBe("From Ann and Bob");
    expect(card?.partyId).toBeUndefined();
  });

  it("turns an invite into a card that opens its room", () => {
    const [card] = groupRecommendations([rec({ partyId: "room-1" })]);
    expect(card?.caption).toBe("Ann invited you to watch together");
    expect(card?.partyId).toBe("room-1");
  });

  it("keeps the invite when the same title was also recommended", () => {
    const cards = groupRecommendations([rec({ id: "r2", from: "Bob" }), rec({ partyId: "room-1" })]);
    expect(cards).toHaveLength(1);
    expect(cards[0]?.partyId).toBe("room-1");
    expect(cards[0]?.ids).toEqual(["r2", "r1"]);
  });
});
