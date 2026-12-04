import { reportProgress } from "../api/endpoints";

const INTERVAL_MS = 10_000;

/**
 * Reports where the viewer is while `video` plays: every 10 seconds, on
 * pause and end, when the page is hidden, and once more on teardown. Nothing
 * is sent before playback has really started, so opening and closing the
 * player can't wipe a saved resume point. Returns the teardown.
 */
export function reportWhilePlaying(video: HTMLVideoElement, id: string): () => void {
  let started = false;
  let last = -1;

  const send = (keepalive = false): void => {
    const ms = Math.floor(video.currentTime * 1000);
    if (!started || ms === last) return;
    last = ms;
    reportProgress(id, ms, keepalive).catch(() => {
      last = -1; // a missed report is covered by the next one
    });
  };
  const flush = (): void => send(true);
  const tick = setInterval(() => {
    if (!video.paused) send();
  }, INTERVAL_MS);
  const begin = (): void => {
    started = true;
  };

  video.addEventListener("playing", begin);
  video.addEventListener("pause", flush);
  video.addEventListener("ended", flush);
  window.addEventListener("pagehide", flush);
  return () => {
    clearInterval(tick);
    video.removeEventListener("playing", begin);
    video.removeEventListener("pause", flush);
    video.removeEventListener("ended", flush);
    window.removeEventListener("pagehide", flush);
    flush();
  };
}
