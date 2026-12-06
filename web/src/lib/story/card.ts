// The shareable summary card, drawn in the browser so nothing leaves the server.
import { listened } from "../wrapped";
import type { SlideSpec } from "./slides";

export type Summary = Extract<SlideSpec, { kind: "summary" }>;

export interface CardLine {
  text: string;
  size: number;
  weight: number;
  y: number;
  alpha: number;
}

export const CARD = { width: 1080, height: 1920, hue: 265 } as const;

/** What goes on the card and where. Pure, so the layout is testable. */
export function cardLayout(s: Summary): CardLine[] {
  const lines: CardLine[] = [
    { text: "SKEIN", size: 44, weight: 700, y: 220, alpha: 0.8 },
    { text: `Your ${s.year} Wrapped`, size: 104, weight: 800, y: 380, alpha: 1 },
    { text: listened(s.minutes), size: 150, weight: 800, y: 700, alpha: 1 },
    { text: "of listening and watching", size: 52, weight: 500, y: 790, alpha: 0.8 },
  ];
  const picks: [string, string | undefined][] = [
    ["Top artist", s.artist],
    ["Top song", s.track],
    ["Top genre", s.genre],
  ];
  let y = 1090;
  for (const [label, value] of picks) {
    if (!value) continue;
    lines.push({ text: label, size: 42, weight: 500, y, alpha: 0.75 });
    lines.push({ text: value, size: 76, weight: 800, y: y + 84, alpha: 1 });
    y += 230;
  }
  return lines;
}

export function drawCard(ctx: CanvasRenderingContext2D, lines: readonly CardLine[]): void {
  const { width, height, hue } = CARD;
  const bg = ctx.createLinearGradient(0, 0, width * 0.4, height);
  bg.addColorStop(0, `hsl(${hue} 70% 30%)`);
  bg.addColorStop(1, `hsl(${hue + 40} 60% 10%)`);
  ctx.fillStyle = bg;
  ctx.fillRect(0, 0, width, height);
  ctx.fillStyle = "#fff";
  ctx.textBaseline = "alphabetic";
  const left = 90;
  for (const l of lines) {
    ctx.globalAlpha = l.alpha;
    ctx.font = `${l.weight} ${l.size}px system-ui, sans-serif`;
    ctx.fillText(l.text, left, l.y, width - left * 2);
  }
  ctx.globalAlpha = 1;
}

/** Renders the card to a PNG. */
export function cardBlob(s: Summary): Promise<Blob> {
  const canvas = document.createElement("canvas");
  canvas.width = CARD.width;
  canvas.height = CARD.height;
  const ctx = canvas.getContext("2d");
  if (!ctx) return Promise.reject(new Error("This browser can't draw the card."));
  drawCard(ctx, cardLayout(s));
  return new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("The card could not be saved."))), "image/png"),
  );
}

/** Hands the card to the user as a file download. */
export async function saveCard(s: Summary): Promise<void> {
  const url = URL.createObjectURL(await cardBlob(s));
  const a = document.createElement("a");
  a.href = url;
  a.download = `skein-wrapped-${s.year}.png`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
