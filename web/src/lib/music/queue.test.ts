import { describe, expect, it } from "vitest";
import { entryKey, insertAfter, queueEnds, queueLeftMs, moveEntry, nextIndex, removeEntry, shuffleAfter, skipIndex } from "./queue";

describe("nextIndex", () => {
  it("stops at the end with repeat off", () => {
    expect(nextIndex(0, 3, "off")).toBe(1);
    expect(nextIndex(2, 3, "off")).toBeNull();
  });
  it("wraps with repeat all", () => {
    expect(nextIndex(2, 3, "all")).toBe(0);
  });
  it("stays put with repeat one", () => {
    expect(nextIndex(1, 3, "one")).toBe(1);
  });
  it("is null for an empty queue", () => {
    expect(nextIndex(0, 0, "all")).toBeNull();
  });
});

describe("skipIndex", () => {
  it("moves on even with repeat one", () => {
    expect(skipIndex(1, 3, "one")).toBe(2);
    expect(skipIndex(2, 3, "one")).toBe(0);
  });
  it("follows nextIndex otherwise", () => {
    expect(skipIndex(2, 3, "off")).toBeNull();
  });
});

describe("shuffleAfter", () => {
  const items = [1, 2, 3, 4, 5, 6];
  it("keeps the head in place and the same members", () => {
    const out = shuffleAfter(items, 1, () => 0.3);
    expect(out.slice(0, 2)).toEqual([1, 2]);
    expect([...out].sort()).toEqual(items);
  });
  it("does not change its input", () => {
    shuffleAfter(items, 0, () => 0.9);
    expect(items).toEqual([1, 2, 3, 4, 5, 6]);
  });
  it("handles the last index", () => {
    expect(shuffleAfter(items, 5)).toEqual(items);
  });
});

describe("moveEntry", () => {
  const abcde = ["a", "b", "c", "d", "e"];
  it("follows the playing entry when it is moved", () => {
    expect(moveEntry(abcde, 1, 3, 1)).toEqual({ items: ["a", "c", "d", "b", "e"], index: 3 });
  });
  it("shifts the playing index when others cross it", () => {
    expect(moveEntry(abcde, 0, 4, 2).index).toBe(1);
    expect(moveEntry(abcde, 4, 0, 2).index).toBe(3);
  });
  it("leaves it alone when the move is clear of it", () => {
    expect(moveEntry(abcde, 3, 4, 0).index).toBe(0);
  });
  it("ignores a bad source", () => {
    expect(moveEntry(abcde, 9, 0, 1)).toEqual({ items: abcde, index: 1 });
  });
});

describe("removeEntry", () => {
  it("moves the playing index back when an earlier entry goes", () => {
    expect(removeEntry(["a", "b", "c"], 0, 2)).toEqual({ items: ["b", "c"], index: 1 });
  });
  it("keeps it when a later entry goes", () => {
    expect(removeEntry(["a", "b", "c"], 2, 0).index).toBe(0);
  });
  it("points at the successor when the playing one goes", () => {
    expect(removeEntry(["a", "b", "c"], 1, 1)).toEqual({ items: ["a", "c"], index: 1 });
  });
});

describe("insertAfter", () => {
  it("puts entries right after the playing one", () => {
    expect(insertAfter(["a", "b", "c"], 0, ["x", "y"])).toEqual(["a", "x", "y", "b", "c"]);
  });
});

describe("entryKey", () => {
  it("differs for the same id queued twice", () => {
    expect(entryKey("a")).not.toBe(entryKey("a"));
  });
});

describe("queue end", () => {
  const track = (durationMs?: number) => ({ key: "k", id: "i", kind: "track" as const, title: "t", ...(durationMs ? { durationMs } : {}) });
  const queue = [track(1000), track(2000), track(3000)];
  it("counts the rest of the playing track and all that follow", () => {
    expect(queueLeftMs(queue, 1, 500)).toBe(3500);
  });
  it("has no end with repeat, live radio or an unknown length", () => {
    expect(queueEnds(queue, 0, "off")).toBe(true);
    expect(queueEnds(queue, 0, "all")).toBe(false);
    expect(queueEnds([...queue, { ...track(), kind: "station" as const }], 0, "off")).toBe(false);
    expect(queueEnds([track()], 0, "off")).toBe(false);
  });
});
