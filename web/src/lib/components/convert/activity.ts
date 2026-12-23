import type { ConvertJob } from "../../api/client";

/** Words for a job's stage, as the admin reads them. */
const stageLabels: Record<string, string> = {
  reading: "Reading the file",
  searching: "Encoding samples",
  encoding: "Encoding",
  checking: "Checking the result",
  placing: "Putting the file in place",
};

/** "4 s ago", "3 min ago", "2 h ago". */
export function ago(iso: string | undefined, now: number): string {
  if (!iso) return "";
  const s = Math.max(0, Math.round((now - Date.parse(iso)) / 1000));
  if (s < 90) return `${s} s ago`;
  if (s < 5400) return `${Math.round(s / 60)} min ago`;
  return `${Math.round(s / 3600)} h ago`;
}

/** "hevc_rkmpp (hardware) QP 28", or "" before the machine picks an encoder. */
export function encoderLine(j: ConvertJob): string {
  if (!j.encoder) return "";
  const kind = j.hardware ? "hardware" : "software";
  const label = j.encoder.startsWith("lib") ? "CRF" : "QP";
  return `${j.encoder} (${kind})${j.quality ? ` ${label} ${j.quality}` : ""}`;
}

/** The parts of a running job's second line, in reading order. */
export function runningParts(j: ConvertJob, now: number): string[] {
  const parts = [`${stageLabels[j.stage ?? ""] ?? "Working"} ${Math.round(j.progress * 100)}%`];
  const enc = encoderLine(j);
  if (enc) parts.push(enc);
  if (j.speed) parts.push(`${j.speed.toFixed(1)}x speed`);
  if (j.node) parts.push(j.node);
  if (j.attempt && j.attempt > 1) parts.push(`attempt ${j.attempt}`);
  if (j.heardAt) parts.push(`last report ${ago(j.heardAt, now)}`);
  return parts;
}

/** The parts of a failed job's second line: the worker, then the error. */
export function failedParts(j: ConvertJob): string[] {
  const error = j.error ?? "Failed";
  if (!j.node) return [error];
  const prefix = `worker ${j.node}: `;
  return [j.node, error.startsWith(prefix) ? error.slice(prefix.length) : error];
}

/** A running job whose machine has said nothing for this long looks stuck. */
export const quietMs = 10 * 60 * 1000;

export function isQuiet(j: ConvertJob, now: number): boolean {
  return j.state === "running" && !!j.heardAt && now - Date.parse(j.heardAt) > quietMs;
}
