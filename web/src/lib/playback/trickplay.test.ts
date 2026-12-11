import { describe, expect, it } from "vitest";
import type { Trickplay } from "../api/client";
import { framePlace } from "./trickplay";

const t: Trickplay = { intervalMs: 10_000, width: 320, height: 180, columns: 10, rows: 10, frames: 250, sheets: 3 };

describe("framePlace", () => {
  it("puts the first frame at the top left of sheet 0", () => {
    expect(framePlace(t, 0)).toEqual({ sheet: 0, x: 0, y: 0 });
  });
  it("walks across a row, then down", () => {
    expect(framePlace(t, 30_000)).toEqual({ sheet: 0, x: 960, y: 0 });
    expect(framePlace(t, 100_000)).toEqual({ sheet: 0, x: 0, y: 180 });
  });
  it("starts the next sheet after 100 frames", () => {
    expect(framePlace(t, 1_000_000)).toEqual({ sheet: 1, x: 0, y: 0 });
  });
  it("holds on the last frame past the end", () => {
    expect(framePlace(t, 9_999_999)).toEqual({ sheet: 2, x: 9 * 320, y: 4 * 180 });
  });
  it("shows nothing without frames", () => {
    expect(framePlace({ ...t, frames: 0 }, 5000)).toBeUndefined();
  });
});
