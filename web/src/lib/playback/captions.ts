// How subtitles look (ADR 0037). One set of values from the server draws
// both the player's cues and the preview in settings, so they cannot drift.
import type { CaptionStyle } from "../api/client";

const SCALE: Record<CaptionStyle["size"], number> = { small: 0.8, medium: 1, large: 1.3, xlarge: 1.7 };
const COLOR: Record<CaptionStyle["color"], string> = { white: "#fff", yellow: "#ffe14d" };
const BACKGROUND: Record<CaptionStyle["background"], string> = {
  none: "background: transparent; text-shadow: none;",
  shadow: "background: transparent; text-shadow: 0 0 4px #000, 1px 1px 3px #000, -1px -1px 3px #000;",
  box: "background: rgb(0 0 0 / 0.78); text-shadow: none;",
};

export const defaultCaptions: CaptionStyle = { position: 14, size: "medium", background: "shadow", color: "white" };

/** The CSS for the text itself, without its size. */
export function captionLook(c: CaptionStyle): string {
  return `color: ${COLOR[c.color]}; ${BACKGROUND[c.background]}`;
}

/** Size as a share of the player's default subtitle size. */
export function captionScale(c: CaptionStyle): number {
  return SCALE[c.size];
}
