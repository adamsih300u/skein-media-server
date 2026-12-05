// Lock-screen and media-key controls, and "now playing" for the OS.
import { imageUrl } from "../images";
import type { QueueEntry } from "./queue";

export interface Transport {
  play(): void;
  pause(): void;
  next(): void;
  prev(): void;
  seek(seconds: number): void;
}

export function bindMediaSession(t: Transport): void {
  if (!("mediaSession" in navigator)) return;
  const s = navigator.mediaSession;
  s.setActionHandler("play", () => t.play());
  s.setActionHandler("pause", () => t.pause());
  s.setActionHandler("nexttrack", () => t.next());
  s.setActionHandler("previoustrack", () => t.prev());
  s.setActionHandler("seekto", (d) => d.seekTime !== undefined && t.seek(d.seekTime));
}

export function publishNowPlaying(entry: QueueEntry, line: string): void {
  if (!("mediaSession" in navigator)) return;
  const src = entry.art ? imageUrl(entry.art, "primary", 512) : undefined;
  navigator.mediaSession.metadata = new MediaMetadata({
    title: entry.title,
    artist: line,
    artwork: src ? [{ src: new URL(src, location.origin).href, sizes: "512x512" }] : [],
  });
}
