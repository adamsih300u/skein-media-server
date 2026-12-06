import { describe, expect, it } from "vitest";
import { cardLayout, type Summary } from "./card";

const base: Summary = { kind: "summary", year: 2026, minutes: 312, artist: "Muse", track: "Uprising", genre: "Rock" };
const texts = (s: Summary): string[] => cardLayout(s).map((l) => l.text);

describe("cardLayout", () => {
  it("leads with the year and the time", () => {
    expect(texts(base).slice(0, 4)).toEqual(["SKEIN", "Your 2026 Wrapped", "5 h 12 min", "of listening and watching"]);
  });

  it("lists each pick under its label", () => {
    expect(texts(base).slice(4)).toEqual(["Top artist", "Muse", "Top song", "Uprising", "Top genre", "Rock"]);
  });

  it("leaves out picks it doesn't have, without gaps", () => {
    const lines = cardLayout({ ...base, artist: undefined, genre: undefined });
    expect(lines.map((l) => l.text).slice(4)).toEqual(["Top song", "Uprising"]);
    expect(lines[4]?.y).toBe(1090);
  });

  it("keeps everything on the card", () => {
    const lines = cardLayout(base);
    expect(Math.max(...lines.map((l) => l.y))).toBeLessThan(1920);
  });
});
