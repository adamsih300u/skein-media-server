import { describe, expect, it } from "vitest";
import type { ItemEditor } from "./api/client";
import { toDraft, toEdit } from "./itemEdit";

const editor: ItemEditor = {
  fromFiles: [],
  current: { name: "Heat", sortName: "heat", year: 1995, overview: "plot", genres: ["Crime"], tagline: "mine" },
  edited: { tagline: "mine" },
};

describe("item edit form", () => {
  it("saves only earlier edits and changed fields", () => {
    const draft = { ...toDraft(editor), overview: "better", genres: "Crime, Drama " };
    expect(toEdit(editor, draft, new Set())).toEqual({ overview: "better", genres: ["Crime", "Drama"], tagline: "mine" });
  });
  it("drops reset fields", () => {
    expect(toEdit(editor, toDraft(editor), new Set(["tagline"] as const))).toEqual({});
  });
  it("can blank a wrong synopsis", () => {
    expect(toEdit(editor, { ...toDraft(editor), overview: "" }, new Set())).toMatchObject({ overview: "" });
  });
});
