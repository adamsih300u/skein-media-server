import { describe, expect, it } from "vitest";
import { hasSeenWrapped, markWrappedSeen, type KeyValueStore } from "./wrappedSeen";

function memory(): KeyValueStore {
  const m = new Map<string, string>();
  return { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => void m.set(k, v) };
}

describe("wrapped seen", () => {
  it("is unseen until marked", () => {
    expect(hasSeenWrapped(memory(), "u1", 2026)).toBe(false);
  });

  it("is kept per user", () => {
    const s = memory();
    markWrappedSeen(s, "u1", 2026);
    expect(hasSeenWrapped(s, "u1", 2026)).toBe(true);
    expect(hasSeenWrapped(s, "u2", 2026)).toBe(false);
  });

  it("comes back for a new year", () => {
    const s = memory();
    markWrappedSeen(s, "u1", 2026);
    expect(hasSeenWrapped(s, "u1", 2027)).toBe(false);
  });
});
