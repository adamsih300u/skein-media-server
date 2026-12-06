import { describe, expect, it } from "vitest";
import { parseSse } from "./sse";
import { localIntent, reconcile, targetNow } from "./sync";

describe("parseSse", () => {
  it("reads whole events and keeps the unfinished one", () => {
    const { events, rest } = parseSse('event: state\ndata: {"a":1}\n\n: keep-alive\n\nevent: state\ndata: {"a"');
    expect(events).toEqual([{ event: "state", data: '{"a":1}' }]);
    expect(rest).toBe('event: state\ndata: {"a"');
  });

  it("joins data lines, defaults the name and accepts CRLF", () => {
    const { events } = parseSse("data: one\r\ndata: two\r\n\r\n");
    expect(events).toEqual([{ event: "message", data: "one\ntwo" }]);
  });

  it("continues across chunks", () => {
    const first = parseSse("event: state\nda");
    const second = parseSse(first.rest + 'ta: {"b":2}\n\n');
    expect(second.events).toEqual([{ event: "state", data: '{"b":2}' }]);
  });
});

describe("room sync", () => {
  it("moves a playing room on by the time since it arrived", () => {
    expect(targetNow({ playing: true, positionMs: 10_000 }, 1000, 3500)).toEqual({ playing: true, seconds: 12.5 });
    expect(targetNow({ playing: false, positionMs: 10_000 }, 1000, 3500)).toEqual({ playing: false, seconds: 10 });
  });

  it("fixes only what differs", () => {
    expect(reconcile({ paused: true, time: 10 }, { playing: true, seconds: 10.4 })).toEqual({ play: true });
    expect(reconcile({ paused: false, time: 10 }, { playing: false, seconds: 10 })).toEqual({ pause: true });
    expect(reconcile({ paused: false, time: 10 }, { playing: true, seconds: 14 })).toEqual({ seekTo: 14 });
    expect(reconcile({ paused: false, time: 10 }, { playing: true, seconds: 10.8 })).toEqual({});
  });

  it("does not send back what the room caused", () => {
    // The room played; the video started: they agree, so nothing is sent.
    expect(localIntent({ paused: false, time: 20 }, { playing: true, seconds: 20.2 })).toBeNull();
    expect(localIntent({ paused: true, time: 20 }, { playing: false, seconds: 20 })).toBeNull();
  });

  it("sends the viewer's own play, pause and seek", () => {
    expect(localIntent({ paused: true, time: 31 }, { playing: true, seconds: 31 })).toEqual({ action: "pause", seconds: 31 });
    expect(localIntent({ paused: false, time: 31 }, { playing: false, seconds: 31 })).toEqual({ action: "play", seconds: 31 });
    expect(localIntent({ paused: false, time: 90 }, { playing: true, seconds: 31 })).toEqual({ action: "seek", seconds: 90 });
  });
});
