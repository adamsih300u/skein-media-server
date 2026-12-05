import { describe, expect, it } from "vitest";
import { chapterAt, locate, nextSleep, nextSpeed, starts, total } from "./timeline";

const parts = [{ durationMs: 1000 }, { durationMs: 2000 }, { durationMs: 500 }];

describe("timeline", () => {
  it("lays files end to end", () => {
    expect(starts(parts)).toEqual([0, 1000, 3000]);
    expect(total(parts)).toBe(3500);
  });

  it("finds the file and offset for a position", () => {
    expect(locate(parts, 0)).toEqual({ index: 0, offsetMs: 0 });
    expect(locate(parts, 999)).toEqual({ index: 0, offsetMs: 999 });
    expect(locate(parts, 1000)).toEqual({ index: 1, offsetMs: 0 });
    expect(locate(parts, 3200)).toEqual({ index: 2, offsetMs: 200 });
  });

  it("clamps positions outside the book", () => {
    expect(locate(parts, -5)).toEqual({ index: 0, offsetMs: 0 });
    expect(locate(parts, 99_999)).toEqual({ index: 2, offsetMs: 499 });
    expect(locate([], 10)).toEqual({ index: 0, offsetMs: 0 });
  });

  it("finds the chapter at a position", () => {
    const chapters = [{ startMs: 0 }, { startMs: 1500 }, { startMs: 3000 }];
    expect(chapterAt(chapters, 0)).toBe(0);
    expect(chapterAt(chapters, 1499)).toBe(0);
    expect(chapterAt(chapters, 1500)).toBe(1);
    expect(chapterAt(chapters, 9999)).toBe(2);
    expect(chapterAt([{ startMs: 500 }], 100)).toBe(-1);
  });

  it("cycles speeds and sleep timers", () => {
    expect(nextSpeed(1)).toBe(1.2);
    expect(nextSpeed(2)).toBe(0.8);
    expect(nextSpeed(1.3)).toBe(0.8);
    expect(nextSleep(0)).toBe(15);
    expect(nextSleep(60)).toBe(0);
  });
});
