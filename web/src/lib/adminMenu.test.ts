import { describe, expect, it } from "vitest";
import { adminEntries, type AdminActions } from "./adminMenu";

const noop = (): void => undefined;
const run: AdminActions = { edit: noop, filterLanguage: noop, queueConversion: noop, editTags: noop };
const labels = (kind: Parameters<typeof adminEntries>[0]): string[] => adminEntries(kind, run).map((e) => e.label);

describe("adminEntries", () => {
  it("lists video actions for a movie", () => {
    expect(labels("movie")).toEqual(["Edit details", "Filter language", "Add to conversion queue"]);
  });
  it("lists tag editing for an album", () => {
    expect(labels("album")).toEqual(["Edit details", "Edit file tags"]);
  });
  it("lists only details for other kinds", () => {
    expect(labels("book")).toEqual(["Edit details"]);
  });
});
