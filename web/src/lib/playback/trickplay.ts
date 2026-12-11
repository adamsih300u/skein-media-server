import type { Trickplay } from "../api/client";
import { getTrickplay, getTrickplaySheet } from "../api/endpoints";

/** Where one preview frame sits: the sheet, and the pixel offset inside it. */
export interface FramePlace {
  sheet: number;
  x: number;
  y: number;
}

/** The frame to show at `ms`, or undefined when the sheets do not reach it. */
export function framePlace(t: Trickplay, ms: number): FramePlace | undefined {
  if (t.frames <= 0) return undefined;
  const n = Math.min(Math.max(Math.floor(ms / t.intervalMs), 0), t.frames - 1);
  const perSheet = t.columns * t.rows;
  const sheet = Math.floor(n / perSheet);
  if (sheet >= t.sheets) return undefined;
  const inSheet = n % perSheet;
  return { sheet, x: (inSheet % t.columns) * t.width, y: Math.floor(inSheet / t.columns) * t.height };
}

/** Preview frames for one title. Sheets load when first needed. */
export class TrickplayFrames {
  readonly layout: Trickplay;
  private readonly id: string;
  private readonly urls = new Map<number, Promise<string>>();

  private constructor(id: string, layout: Trickplay) {
    this.id = id;
    this.layout = layout;
  }

  /** The title's frames, or null when it has none yet. */
  static async open(id: string): Promise<TrickplayFrames | null> {
    try {
      return new TrickplayFrames(id, await getTrickplay(id));
    } catch {
      return null;
    }
  }

  /** An object URL for the sheet; it is fetched once. */
  sheetUrl(n: number): Promise<string> {
    let url = this.urls.get(n);
    if (!url) {
      url = getTrickplaySheet(this.id, n).then((b) => URL.createObjectURL(b));
      this.urls.set(n, url);
    }
    return url;
  }

  close(): void {
    for (const u of this.urls.values()) void u.then((x) => URL.revokeObjectURL(x));
    this.urls.clear();
  }
}
