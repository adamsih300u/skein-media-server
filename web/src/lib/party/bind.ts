import type { PartySession } from "./session.svelte";
import { localIntent, reconcile } from "./sync";

/**
 * Makes a <video> follow a room, and the room follow the viewer's own play,
 * pause and seek. Returns the detach, which also leaves the room.
 */
export function bindVideo(video: HTMLVideoElement, session: PartySession): () => void {
  // Move the video to where the room is. Seeking first, so a play that
  // follows starts from the right place.
  const follow = (): void => {
    const target = session.target();
    if (!target || video.readyState === 0) return;
    const fix = reconcile({ paused: video.paused, time: video.currentTime }, target);
    if (fix.seekTo !== undefined) video.currentTime = fix.seekTo;
    if (fix.play) video.play().catch(() => {}); // blocked autoplay: the viewer presses play, which then reaches the room
    if (fix.pause) video.pause();
  };

  // Tell the room what the viewer did, unless the room caused it.
  const speak = (): void => {
    const target = session.target();
    if (!target || video.readyState === 0) return;
    const intent = localIntent({ paused: video.paused, time: video.currentTime }, target);
    if (intent) void session.send(intent.action, intent.seconds).catch(() => {});
  };

  session.onstate = follow;
  const events = ["play", "pause", "seeked"] as const;
  for (const e of events) video.addEventListener(e, speak);
  video.addEventListener("loadedmetadata", follow);
  void session.join();
  return () => {
    for (const e of events) video.removeEventListener(e, speak);
    video.removeEventListener("loadedmetadata", follow);
    session.onstate = () => {};
    session.leave();
  };
}
