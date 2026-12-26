import { describe, expect, it } from "vitest";
import { collectionEntries, filterPath, genreEntries, readFilter, sameFilter } from "./titleFilter";

describe("titleFilter", () => {
  it("round-trips a choice through the address", () => {
    for (const f of [{ genre: "Action & Adventure" }, { collectionId: "c1" }, {}]) {
      const url = new URL(filterPath("/library/a", f), "http://x");
      expect(readFilter(url.searchParams)).toEqual(f);
    }
  });

  it("holds one choice at a time", () => {
    expect(readFilter(new URLSearchParams("genre=War&collection=c1"))).toEqual({ genre: "War" });
  });

  it("lists entries in the server's order", () => {
    const f = { genres: [{ name: "Comedy", count: 2 }, { name: "War", count: 1 }], collections: [{ id: "c1", name: "Christmas", count: 3 }] };
    expect(genreEntries(f).map((e) => e.label)).toEqual(["Comedy", "War"]);
    expect(collectionEntries(f)[0]).toEqual({ label: "Christmas", count: 3, filter: { collectionId: "c1" } });
  });

  it("compares choices", () => {
    expect(sameFilter({ genre: "War" }, { genre: "War" })).toBe(true);
    expect(sameFilter({ genre: "War" }, {})).toBe(false);
  });
});
