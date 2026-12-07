import { describe, expect, it } from "vitest";
import type { NowPlayingReport } from "./api/client";
import { beat, BEAT_MS, pick } from "./nowPlayingBeat";

const at = (id: string, paused = false): NowPlayingReport => ({ kind: "item", id, positionMs: 0, paused });

describe("now playing beat", () => {
  it("prefers what is playing over what is paused", () => {
    expect(pick([at("a", true), at("b")])?.id).toBe("b");
    expect(pick([at("a", true)])?.id).toBe("a");
    expect(pick([])).toBeUndefined();
  });

  it("sends at once on a change and otherwise at the interval", () => {
    const sent = { report: at("a"), at: 0 };
    expect(beat(undefined, at("a"), 0)).toEqual({ send: at("a") });
    expect(beat(sent, at("a"), 1000)).toBeNull();
    expect(beat(sent, at("a", true), 1000)).toEqual({ send: at("a", true) });
    expect(beat(sent, at("b"), 1000)).toEqual({ send: at("b") });
    expect(beat(sent, at("a"), BEAT_MS)).toEqual({ send: at("a") });
  });

  it("says when playback is gone, once there was any", () => {
    expect(beat({ report: at("a"), at: 0 }, undefined, 1)).toEqual({ stop: "a" });
    expect(beat(undefined, undefined, 1)).toBeNull();
  });
});
