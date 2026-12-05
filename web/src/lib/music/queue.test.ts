import { describe, expect, it } from "vitest";
import { entryKey, nextIndex, shuffleAfter, skipIndex } from "./queue";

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

describe("entryKey", () => {
  it("differs for the same id queued twice", () => {
    expect(entryKey("a")).not.toBe(entryKey("a"));
  });
});
