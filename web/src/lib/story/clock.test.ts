import { describe, expect, it } from "vitest";
import { fill, next, prev, start, tick } from "./clock";

const D = [1000, 2000, 1000];

describe("story clock", () => {
  it("stays on a slide until its time is up", () => {
    expect(tick(start, 400, D)).toEqual({ index: 0, elapsed: 400, done: false });
    expect(tick(start, 1000, D)).toEqual({ index: 1, elapsed: 0, done: false });
  });

  it("finishes after the last slide and then stops", () => {
    const last = { index: 2, elapsed: 900, done: false };
    const end = tick(last, 200, D);
    expect(end).toEqual({ index: 2, elapsed: 0, done: true });
    expect(tick(end, 5000, D)).toBe(end);
  });

  it("does nothing with no slides", () => {
    expect(tick(start, 100, [])).toBe(start);
  });

  it("goes back one slide, or restarts one that is well under way", () => {
    expect(prev({ index: 2, elapsed: 300, done: false })).toEqual({ index: 1, elapsed: 0, done: false });
    expect(prev({ index: 2, elapsed: 1500, done: false })).toEqual({ index: 2, elapsed: 0, done: false });
    expect(prev(start)).toEqual(start);
    expect(prev({ index: 2, elapsed: 0, done: true })).toEqual({ index: 2, elapsed: 0, done: false });
  });

  it("next on the last slide ends the story", () => {
    expect(next({ index: 1, elapsed: 5, done: false }, 3).index).toBe(2);
    expect(next({ index: 2, elapsed: 5, done: false }, 3).done).toBe(true);
  });

  it("fills bars before, at and after the current slide", () => {
    const s = { index: 1, elapsed: 1000, done: false };
    expect(fill(s, 0, D)).toBe(1);
    expect(fill(s, 1, D)).toBe(0.5);
    expect(fill(s, 2, D)).toBe(0);
    expect(fill({ index: 2, elapsed: 0, done: true }, 2, D)).toBe(1);
  });
});
