import { describe, expect, it } from "vitest";
import type { LibraryLayout } from "./api/client";
import { move } from "./layout";

const entry = (id: string): LibraryLayout => ({ libraryId: id, hidden: false, homeRow: false });
const ids = (l: LibraryLayout[]): string[] => l.map((e) => e.libraryId);

describe("move", () => {
  const list = [entry("a"), entry("b"), entry("c")];
  it("moves an entry down and up", () => {
    expect(ids(move(list, 0, 1))).toEqual(["b", "a", "c"]);
    expect(ids(move(list, 2, -1))).toEqual(["a", "c", "b"]);
  });
  it("stays put at the ends and for a bad index", () => {
    expect(ids(move(list, 0, -1))).toEqual(["a", "b", "c"]);
    expect(ids(move(list, 2, 1))).toEqual(["a", "b", "c"]);
    expect(ids(move(list, 9, -1))).toEqual(["a", "b", "c"]);
  });
  it("does not change the original", () => {
    move(list, 0, 1);
    expect(ids(list)).toEqual(["a", "b", "c"]);
  });
});
