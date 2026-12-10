import type { TranscodeReport } from "../api/client";

type Encoder = TranscodeReport["codecs"][number]["encoders"][number];

/** Failed encoders that share one cause, shown on a single line. */
export interface Unavailable {
  names: string[];
  reason: string;
  /** ffmpeg's full line for each distinct failure, for a tooltip. */
  detail: string;
}

/** Groups failed encoders by their short reason, in report order. */
export function unavailable(encoders: Encoder[]): Unavailable[] {
  const groups = new Map<string, Unavailable>();
  for (const e of encoders) {
    if (e.status !== "failed") continue;
    const reason = e.reason ?? "failed";
    const g = groups.get(reason) ?? { names: [], reason, detail: "" };
    g.names.push(e.name);
    if (e.detail && !g.detail.includes(e.detail)) g.detail = g.detail ? `${g.detail}\n${e.detail}` : e.detail;
    groups.set(reason, g);
  }
  return [...groups.values()];
}

/** The build line: the ffmpeg version, then each pinned source except ffmpeg itself when it repeats the version. */
export function buildLine(report: TranscodeReport): string {
  const parts = [`ffmpeg ${report.version || "(unknown version)"}`];
  for (const [k, v] of Object.entries(report.pins)) {
    if (k === "ffmpeg" && report.version && v.startsWith(report.version)) continue;
    parts.push(`${k} ${v.slice(0, 8)}`);
  }
  return parts.join(" · ");
}

/** Last part of a device path, e.g. "mpp_service" or "dri" for /dev/dri/renderD*. */
export function deviceName(path: string): string {
  const parts = path.split("/").filter((p) => p !== "" && p !== "dev");
  return parts[0] ?? path;
}
