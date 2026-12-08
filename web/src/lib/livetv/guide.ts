// Layout of the guide grid: where each listing sits in the shown window.
import type { LiveProgram } from "../api/client";

export interface Block {
  program: LiveProgram;
  /** Position and width as percentages of the window. */
  left: number;
  width: number;
}

/** The listings that fall in [from, to), clipped to it. */
export function blocks(programs: LiveProgram[], from: string, to: string): Block[] {
  const start = Date.parse(from);
  const span = Date.parse(to) - start;
  return programs.flatMap((program) => {
    const a = Math.max(Date.parse(program.start) - start, 0);
    const b = Math.min(Date.parse(program.stop) - start, span);
    return b > a ? [{ program, left: (a / span) * 100, width: ((b - a) / span) * 100 }] : [];
  });
}

/** Half-hour marks across the window. */
export function marks(from: string, to: string): number[] {
  const out: number[] = [];
  for (let t = Date.parse(from); t < Date.parse(to); t += 30 * 60_000) out.push(t);
  return out;
}

export const onAt = (programs: LiveProgram[], now: number): LiveProgram | undefined =>
  programs.find((p) => Date.parse(p.start) <= now && now < Date.parse(p.stop));
