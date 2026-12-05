// Turns a queue entry into something a deck can play: the server's plan for
// a track (the file itself, or a FLAC/AAC conversion), or a station relay.
import { withStreamToken } from "../api/client";
import { getItem, planPlayback } from "../api/endpoints";
import { browserCapabilities } from "../playback/capabilities";
import type { ReplayGain } from "./replaygain";
import type { QueueEntry } from "./queue";

export interface Source {
  url: string;
  /** The server converts this one: it can't be range-seeked, so a jump asks again with `start`. */
  converted: boolean;
  line?: string | undefined;
  replayGain?: ReplayGain | undefined;
}

export async function resolve(entry: QueueEntry): Promise<Source> {
  if (entry.kind === "station") {
    return { url: withStreamToken(`/api/v1/radio/${entry.id}/stream`), converted: false };
  }
  const [caps, detail] = await Promise.all([browserCapabilities(), getItem(entry.id)]);
  const plan = await planPlayback(entry.id, caps);
  if (!plan.streamUrl) throw new Error("This track can't be played here.");
  const m = detail.music;
  return {
    url: withStreamToken(plan.streamUrl),
    converted: plan.streamUrl.includes("/audio?"),
    line: m ? [m.artist, m.album].filter(Boolean).join(" · ") : undefined,
    replayGain: m?.replayGain,
  };
}

/** The same converted stream, starting `ms` into the track. */
export const seekedUrl = (url: string, ms: number): string =>
  url.replace(/([?&])start=\d+&?/, "$1").replace(/[?&]$/, "") + `&start=${Math.round(ms)}`;
