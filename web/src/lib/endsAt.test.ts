import { describe, expect, it } from "vitest";
import { endsAt } from "./endsAt";

// Same cases as EndTimeTests.swift.
const now = Date.UTC(2026, 11, 7, 22, 15);
const at = (ms: number): string => endsAt(ms, now, "en-GB", "UTC");

describe("endsAt", () => {
  it("adds what is left to the clock", () => {
    expect(at(6_720_000)).toBe("00:07");
    expect(at(90_000)).toBe("22:16");
  });
  it("says nothing when nothing is left or the length is unknown", () => {
    for (const ms of [0, -5000, Number.NaN, Number.POSITIVE_INFINITY]) expect(at(ms)).toBe("");
  });
});
