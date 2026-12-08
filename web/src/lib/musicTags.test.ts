import { describe, expect, it } from "vitest";
import { tagChanges, tagDraft } from "./musicTags";

const current = { album: "Abby Road", albumArtist: "The Beatles", year: 1969, genres: ["Rock"], compilation: false };

describe("music tag form", () => {
  it("writes nothing when nothing changed", () => {
    expect(tagChanges(current, tagDraft(current))).toEqual({});
  });
  it("writes only changed fields, with numbers as numbers", () => {
    const draft = { ...tagDraft(current), album: "Abbey Road", year: "1970" };
    expect(tagChanges(current, draft)).toEqual({ album: "Abbey Road", year: 1970 });
  });
});
