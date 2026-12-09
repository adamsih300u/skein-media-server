import { describe, expect, it } from "vitest";
import { ago, dayLabel } from "./when";

const now = new Date(2026, 11, 8, 21, 30);
const at = (day: number, hour: number, min = 0): string => new Date(2026, 11, day, hour, min).toISOString();

describe("ago", () => {
  it("counts minutes, then hours, within today", () => {
    expect(ago(at(8, 21, 29), now)).toBe("Just now");
    expect(ago(at(8, 21, 0), now)).toBe("30 min ago");
    expect(ago(at(8, 18, 0), now)).toBe("3 h ago");
  });
  it("goes by calendar day after that", () => {
    expect(ago(at(7, 23, 0), now)).toBe("Yesterday");
    expect(ago(at(3, 12), now)).toContain("3");
  });
});

describe("dayLabel", () => {
  it("names today and yesterday", () => {
    expect(dayLabel(at(8, 0, 5), now)).toBe("Today");
    expect(dayLabel(at(7, 23, 55), now)).toBe("Yesterday");
  });
});
