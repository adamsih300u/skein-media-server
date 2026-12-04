import type { PlaybackPlan } from "../api/client";
import { summarize } from "./explain";

export type StatRow = readonly [label: string, value: string];

const mbps = (bps: number): string => `${(bps / 1e6).toFixed(1)} Mbit/s`;
const secs = (s: number): string => `${s.toFixed(1)} s`;

/** Seconds buffered ahead of the playhead. */
function bufferedAhead(v: HTMLVideoElement): number {
  for (let i = 0; i < v.buffered.length; i++) {
    if (v.currentTime >= v.buffered.start(i) && v.currentTime <= v.buffered.end(i)) return v.buffered.end(i) - v.currentTime;
  }
  return 0;
}

function sourceRows(plan: PlaybackPlan): StatRow[] {
  const v = plan.videoStream;
  const a = plan.audioTracks?.find((t) => t.index === plan.audioIndex);
  const rows: StatRow[] = [["Container", plan.container]];
  if (v) {
    const fps = v.frameRate ? ` @ ${Math.round(v.frameRate * 100) / 100} fps` : "";
    const bits = v.bitDepth ? `, ${v.bitDepth}-bit` : "";
    const rate = v.bitRate ? `, ${mbps(v.bitRate)}` : "";
    rows.push(["Source video", `${v.codec} ${v.width ?? "?"}x${v.height ?? "?"}${fps}${bits}${rate}`]);
  }
  if (a) rows.push(["Source audio", `${a.codec}${a.channels ? ` ${a.channels}ch` : ""}${a.language ? `, ${a.language}` : ""}`]);
  return rows;
}

/** The numbers behind the stats overlay: what the server did and what the player is doing. */
export function readStats(video: HTMLVideoElement | undefined, plan: PlaybackPlan, bandwidthBps: number): StatRow[] {
  const rows: StatRow[] = [
    ["Delivery", plan.mode === "direct" ? "direct play (file as is)" : `${plan.mode} over HLS`],
    ...(plan.mode === "direct" ? [] : ([["Streams", summarize(plan)]] satisfies StatRow[])),
    ...sourceRows(plan),
  ];
  if (plan.reasons.length > 0) rows.push(["Because", plan.reasons.map((r) => `${r.part}: ${r.value}`).join("; ")]);
  if (!video) return rows;
  const q = video.getVideoPlaybackQuality?.();
  rows.push(
    ["Display", `${video.videoWidth}x${video.videoHeight} in a ${video.clientWidth}x${video.clientHeight} view`],
    ["Buffer", secs(bufferedAhead(video))],
    ["Position", `${secs(video.currentTime)}${Number.isFinite(video.duration) ? ` of ${secs(video.duration)}` : ""}`],
  );
  if (q) rows.push(["Frames", `${q.droppedVideoFrames} dropped of ${q.totalVideoFrames}`]);
  if (bandwidthBps > 0) rows.push(["Network", `${mbps(bandwidthBps)} (estimated)`]);
  return rows;
}
