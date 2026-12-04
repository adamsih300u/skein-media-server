import { authHeaders, withStreamToken } from "../api/client";

/** A running HLS playback: stop it, or ask what the network is doing. */
export interface HlsSession {
  stop: () => void;
  /** hls.js's bandwidth estimate in bit/s; 0 when unknown (native HLS). */
  bandwidth: () => number;
}

const idle: HlsSession = { stop: () => {}, bandwidth: () => 0 };

/**
 * Plays an HLS playlist in `video` and returns the running session.
 * hls.js is preferred wherever the browser has Media Source Extensions: it
 * sends the session token as a header, so segment requests are authorised.
 * Native HLS (Safari) is the fallback. It can't send headers, and the
 * playlist's relative segment URLs don't inherit `api_key`.
 */
export async function attachHls(
  video: HTMLVideoElement,
  url: string,
  startSec: number,
  onError: (message: string) => void,
): Promise<HlsSession> {
  const { default: Hls } = await import("hls.js");
  if (Hls.isSupported()) {
    const hls = new Hls({
      startPosition: startSec > 0 ? startSec : -1,
      xhrSetup: (xhr) => {
        for (const [k, v] of Object.entries(authHeaders())) xhr.setRequestHeader(k, v);
      },
    });
    hls.on(Hls.Events.ERROR, (_e, data) => {
      if (data.fatal) onError(`Playback failed (${data.details}).`);
    });
    hls.loadSource(url);
    hls.attachMedia(video);
    return { stop: () => hls.destroy(), bandwidth: () => hls.bandwidthEstimate || 0 };
  }
  if (video.canPlayType("application/vnd.apple.mpegurl")) {
    video.src = withStreamToken(url);
    return { ...idle, stop: () => video.removeAttribute("src") };
  }
  onError("This browser can't play HLS.");
  return idle;
}
