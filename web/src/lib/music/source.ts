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
  const [src, detail] = await Promise.all([planSource(entry.id), getItem(entry.id)]);
  const m = detail.music;
  return { ...src, line: m ? [m.artist, m.album].filter(Boolean).join(" · ") : undefined, replayGain: m?.replayGain };
}

/** How to play one audio file here: as it is, or converted by the server. */
export async function planSource(id: string): Promise<Source> {
  const plan = await planPlayback(id, await browserCapabilities());
  if (!plan.streamUrl) throw new Error("This file can't be played here.");
  return { url: withStreamToken(plan.streamUrl), converted: plan.streamUrl.includes("/audio?") };
}

/** The same converted stream, starting `ms` into the track. */
export const seekedUrl = (url: string, ms: number): string =>
  url.replace(/([?&])start=\d+&?/, "$1").replace(/[?&]$/, "") + `&start=${Math.round(ms)}`;
