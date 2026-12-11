import { describe, expect, it } from "vitest";
import { inCredits, introAt } from "./markers";

const intro = { startMs: 30_000, endMs: 75_000 };

describe("introAt", () => {
  it("offers the skip only inside the intro", () => {
    expect(introAt(intro, 10)).toBeUndefined();
    expect(introAt(intro, 30)).toEqual({ endSeconds: 75 });
    expect(introAt(intro, 74.9)).toEqual({ endSeconds: 75 });
    expect(introAt(intro, 75)).toBeUndefined();
  });
  it("offers nothing without markers", () => {
    expect(introAt(undefined, 40)).toBeUndefined();
  });
});

describe("inCredits", () => {
  const credits = { startMs: 2_400_000, endMs: 2_500_000 };
  it("is true from the start of the credits on", () => {
    expect(inCredits(credits, 2399)).toBe(false);
    expect(inCredits(credits, 2400)).toBe(true);
    expect(inCredits(credits, 2600)).toBe(true);
  });
  it("is false without a credits span", () => {
    expect(inCredits(undefined, 2600)).toBe(false);
  });
});
