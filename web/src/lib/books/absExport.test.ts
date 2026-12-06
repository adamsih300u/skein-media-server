import { describe, expect, it } from "vitest";
import { absImport } from "./absExport";

const me = JSON.stringify({
  id: "u1",
  mediaProgress: [
    { libraryItemId: "li1", currentTime: 120.5, isFinished: false, lastUpdate: 1700000000000 },
    { libraryItemId: "li2", currentTime: 9000, isFinished: true },
    { libraryItemId: "pod", episodeId: "ep1", currentTime: 5 }, // a podcast episode
    { libraryItemId: "li4", currentTime: "oops" },
  ],
  bookmarks: [{ libraryItemId: "li1", time: 60, title: "Good bit" }, { libraryItemId: "li3", time: 1 }, { time: 5 }],
});
const items = JSON.stringify({
  results: [
    { id: "li1", relPath: "Ann/One" },
    { id: "li2", relPath: "Ann/Two" },
    { id: "li3", relPath: "Bob/Three" },
    { id: "unused", relPath: "Zed/Nope" },
  ],
});

describe("absImport", () => {
  it("keeps books, drops podcast episodes and unreadable records, and only the paths it needs", () => {
    const got = absImport(me, items);
    expect(got.progress).toEqual([
      { itemId: "li1", currentTime: 120.5, isFinished: false, lastUpdate: 1700000000000 },
      { itemId: "li2", currentTime: 9000, isFinished: true },
    ]);
    expect(got.bookmarks).toEqual([
      { itemId: "li1", time: 60, title: "Good bit" },
      { itemId: "li3", time: 1, title: "" },
    ]);
    expect(got.paths).toEqual({ li1: "Ann/One", li2: "Ann/Two", li3: "Bob/Three" });
  });

  it("accepts a user wrapped in {user} and items as a bare array", () => {
    const got = absImport(JSON.stringify({ user: JSON.parse(me) }), JSON.stringify(JSON.parse(items).results));
    expect(Object.keys(got.paths)).toHaveLength(3);
  });

  it("says which file is wrong", () => {
    expect(() => absImport("nope", items)).toThrow(/user file is not valid JSON/);
    expect(() => absImport("{}", items)).toThrow(/no listening progress/);
    expect(() => absImport(me, "{}")).toThrow(/no items/);
    expect(() => absImport(me, "x")).toThrow(/library file is not valid JSON/);
  });
});
