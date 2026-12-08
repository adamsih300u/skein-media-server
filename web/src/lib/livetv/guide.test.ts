import { describe, expect, it } from "vitest";
import { blocks, marks, onAt } from "./guide";

const program = (start: string, stop: string) => ({ title: start, start: `2026-12-07T${start}:00Z`, stop: `2026-12-07T${stop}:00Z` });
const from = "2026-12-07T19:00:00Z";
const to = "2026-12-07T21:00:00Z";

describe("guide grid", () => {
  it("clips listings to the window and drops those outside it", () => {
    const got = blocks([program("18:30", "19:30"), program("20:30", "22:00"), program("17:00", "19:00")], from, to);
    expect(got.map((b) => [b.left, b.width])).toEqual([
      [0, 25],
      [75, 25],
    ]);
  });
  it("marks every half hour", () => expect(marks(from, to)).toHaveLength(4));
  it("finds what is on", () => {
    const list = [program("19:00", "19:30"), program("19:30", "20:00")];
    expect(onAt(list, Date.parse("2026-12-07T19:30:00Z"))).toBe(list[1]);
    expect(onAt(list, Date.parse("2026-12-07T21:00:00Z"))).toBeUndefined();
  });
});
