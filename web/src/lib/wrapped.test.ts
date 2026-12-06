import { describe, expect, it } from "vitest";
import { isWrappedSeason, kindLabel, listened, wrappedLabel } from "./wrapped";

describe("wrapped helpers", () => {
  it("is season only in December", () => {
    expect(isWrappedSeason(new Date(2026, 11, 1))).toBe(true);
    expect(isWrappedSeason(new Date(2026, 10, 30))).toBe(false);
    expect(isWrappedSeason(new Date(2027, 0, 1))).toBe(false);
  });

  it("labels the button with the year", () => {
    expect(wrappedLabel(new Date(2026, 11, 6))).toBe("2026 Wrapped!");
  });

  it("words listening time", () => {
    expect(listened(0)).toBe("0 min");
    expect(listened(42)).toBe("42 min");
    expect(listened(120)).toBe("2 h");
    expect(listened(312)).toBe("5 h 12 min");
  });

  it("names kinds, passing unknown ones through", () => {
    expect(kindLabel("track")).toBe("Songs");
    expect(kindLabel("podcast")).toBe("podcast");
  });
});
