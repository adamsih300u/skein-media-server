import { describe, expect, it } from "vitest";
import { gainFactor, type ReplayGain } from "./replaygain";

const db = (x: number) => 10 ** (x / 20);

describe("gainFactor", () => {
  it("is 1 with no tags or mode off", () => {
    expect(gainFactor(undefined, "track")).toBe(1);
    expect(gainFactor({ trackGain: -6 } as ReplayGain, "off")).toBe(1);
    expect(gainFactor({} as ReplayGain, "track")).toBe(1);
  });
  it("applies the chosen mode's gain", () => {
    const rg = { trackGain: -6, albumGain: -3 } as ReplayGain;
    expect(gainFactor(rg, "track")).toBeCloseTo(db(-6));
    expect(gainFactor(rg, "album")).toBeCloseTo(db(-3));
  });
  it("falls back to the other tag", () => {
    expect(gainFactor({ albumGain: -4 } as ReplayGain, "track")).toBeCloseTo(db(-4));
    expect(gainFactor({ trackGain: -5 } as ReplayGain, "album")).toBeCloseTo(db(-5));
  });
  it("adds the preamp", () => {
    expect(gainFactor({ trackGain: -6 } as ReplayGain, "track", 2)).toBeCloseTo(db(-4));
  });
  it("never boosts past the tagged peak", () => {
    const rg = { trackGain: 6, trackPeak: 0.9 } as ReplayGain;
    expect(gainFactor(rg, "track")).toBeCloseTo(1 / 0.9);
  });
  it("leaves a cut alone when the peak allows", () => {
    const rg = { trackGain: -6, trackPeak: 0.9 } as ReplayGain;
    expect(gainFactor(rg, "track")).toBeCloseTo(db(-6));
  });
});
