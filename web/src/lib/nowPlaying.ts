// Every player on this page registers here; one timer tells the server what is
// playing (Admin > Now Playing).
import type { NowPlayingReport } from "./api/client";
import { reportNowPlaying, stopNowPlaying } from "./api/nowPlayingEndpoints";
import { beat, pick, type Sent } from "./nowPlayingBeat";

/** What a player has loaded, or null when it has nothing. */
export type PlayerSnapshot = () => Omit<NowPlayingReport, "client"> | null;

const players = new Set<PlayerSnapshot>();
let sent: Sent | undefined;
let timer: ReturnType<typeof setInterval> | undefined;

function tick(keepalive = false): void {
  const loaded = [...players].flatMap((snapshot) => {
    const r = snapshot();
    return r ? [{ ...r, client: "Skein Web", positionMs: Math.max(Math.round(r.positionMs), 0) }] : [];
  });
  const next = beat(sent, pick(loaded), Date.now());
  if (!next) return;
  if ("stop" in next) {
    sent = undefined;
    stopNowPlaying(next.stop, keepalive).catch(() => {}); // it lapses by itself
  } else {
    sent = { report: next.send, at: Date.now() };
    reportNowPlaying(next.send, keepalive).catch(() => {}); // the next beat retries
  }
}

/** Registers a player. Returns the removal, which reports at once. */
export function announce(snapshot: PlayerSnapshot): () => void {
  players.add(snapshot);
  if (!timer) {
    timer = setInterval(() => tick(), 1000);
    addEventListener("pagehide", () => {
      if (sent) stopNowPlaying(sent.report.id, true).catch(() => {});
      sent = undefined;
    });
  }
  return () => {
    players.delete(snapshot);
    tick(true);
  };
}
