import { describe, expect, it } from "vitest";
import type { Session } from "./api/client";
import { forget, othersThan, parseSaved, remember } from "./accounts";

const sess = (id: string, token: string): Session => ({ token, user: { id, name: id } }) as Session;

describe("accounts", () => {
  it("replaces an older session of the same user and puts it first", () => {
    const list = remember([sess("a", "1"), sess("b", "2")], sess("b", "3"));
    expect(list.map((s) => s.token)).toEqual(["3", "1"]);
  });

  it("forgets one user", () => {
    expect(forget([sess("a", "1"), sess("b", "2")], "a").map((s) => s.user.id)).toEqual(["b"]);
  });

  it("lists the others", () => {
    expect(othersThan([sess("a", "1"), sess("b", "2")], "a").map((s) => s.user.id)).toEqual(["b"]);
  });

  it("ignores junk", () => {
    expect(parseSaved("nope")).toEqual([]);
    expect(parseSaved('[{"x":1}]')).toEqual([]);
    expect(parseSaved(null)).toEqual([]);
  });
});
