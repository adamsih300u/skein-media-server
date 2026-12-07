import { describe, expect, it } from "vitest";
import type { Wrapped, WrappedEntry } from "../api/client";
import { buildSlides, durationsOf } from "./slides";

const entry = (name: string): WrappedEntry => ({ id: name, name, artId: name, detail: "", plays: 3 });

const base: Wrapped = {
  year: 2026, years: [2026], plays: 10, minutes: 300, activeDays: 4, longestStreak: 1,
  kinds: [], tracks: [], albums: [], artists: [], genres: [], screen: [], books: [], insights: [],
};

const kinds = (w: Wrapped): string[] => buildSlides(w).map((s) => s.kind);

describe("buildSlides", () => {
  it("makes no story from an empty year", () => {
    expect(buildSlides({ ...base, plays: 0 })).toEqual([]);
  });

  it("keeps a quiet year short", () => {
    expect(kinds(base)).toEqual(["intro", "total", "summary"]);
  });

  it("adds slides only for what there is", () => {
    const w: Wrapped = {
      ...base,
      longestStreak: 5,
      artists: [entry("A")],
      tracks: Array.from({ length: 9 }, (_, i) => entry(`T${i}`)),
      genres: [{ name: "Rock", plays: 4 }],
      books: [entry("B")],
    };
    expect(kinds(w)).toEqual(["intro", "total", "streak", "artist", "tracks", "genres", "books", "summary"]);
    const tracks = buildSlides(w).find((s) => s.kind === "tracks");
    expect(tracks?.kind === "tracks" && tracks.entries).toHaveLength(5);
  });

  it("puts the headline picks on the summary", () => {
    const w: Wrapped = { ...base, artists: [entry("A")], tracks: [entry("T")], genres: [{ name: "Jazz", plays: 2 }] };
    const last = buildSlides(w).at(-1);
    expect(last).toMatchObject({ kind: "summary", artist: "A", track: "T", genre: "Jazz" });
  });

  it("shows each insight before the summary, in the server's order", () => {
    const insight = (id: string) => ({ id, title: id, headline: id, detail: id, strength: 1 });
    const w: Wrapped = { ...base, insights: [insight("a"), insight("b")] };
    expect(kinds(w)).toEqual(["intro", "total", "insight", "insight", "summary"]);
  });

  it("gives every slide a time", () => {
    expect(durationsOf(buildSlides(base))).toEqual([4000, 7000, 9000]);
  });
});
