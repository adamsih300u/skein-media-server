import { describe, expect, it } from "vitest";
import { introAt } from "./markers";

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
