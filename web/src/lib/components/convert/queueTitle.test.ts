import { describe, expect, it } from "vitest";
import type { ConvertJob } from "../../api/client";
import { jobTitle } from "./queueTitle";

const base = { kind: "episode", seriesName: "Wheel of Fortune", name: "Bella Italia 1" } as ConvertJob;

describe("jobTitle", () => {
  it("shows season and episode numbers", () => {
    expect(jobTitle({ ...base, seasonNumber: 1, episodeNumber: 2 })).toBe("Wheel of Fortune · S01E02 · Bella Italia 1");
  });
  it("shows the air date when an episode has no number", () => {
    expect(jobTitle({ ...base, seasonNumber: 34, airDate: "2017-03-06" })).toBe(
      "Wheel of Fortune · 2017-03-06 · Bella Italia 1",
    );
  });
  it("shows no code when there is neither", () => {
    expect(jobTitle(base)).toBe("Wheel of Fortune · Bella Italia 1");
  });
  it("shows a movie by its name", () => {
    expect(jobTitle({ kind: "movie", name: "Bella Italia 1" } as ConvertJob)).toBe("Bella Italia 1");
  });
});
