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

export const defaultCaptions: CaptionStyle = { position: 10, size: "medium", background: "shadow", color: "white" };

/** The CSS for the text itself, without its size. */
export function captionLook(c: CaptionStyle): string {
  return `color: ${COLOR[c.color]}; ${BACKGROUND[c.background]}`;
}

/** Size as a share of the player's default subtitle size. */
export function captionScale(c: CaptionStyle): number {
  return SCALE[c.size];
}

const STYLE_ID = "skein-captions";

/** Makes every video's cues wear `c`. */
export function wearCaptions(c: CaptionStyle): void {
  let el = document.getElementById(STYLE_ID);
  if (!el) {
    el = document.createElement("style");
    el.id = STYLE_ID;
    document.head.append(el);
  }
  el.textContent = `video::cue { ${captionLook(c)} font-size: ${Math.round(captionScale(c) * 100)}%; }`;
}

/** Lifts each cue so its bottom edge sits `position` percent above the picture's bottom. */
export function placeCues(track: TextTrack, c: CaptionStyle): void {
  for (const cue of Array.from(track.cues ?? [])) {
    if (!(cue instanceof VTTCue)) continue;
    cue.snapToLines = false;
    cue.lineAlign = "end";
    cue.line = 100 - c.position;
  }
}

/** Places the cues of every subtitle track on `video`. */
export function placeAll(video: HTMLVideoElement, c: CaptionStyle): void {
  for (const t of Array.from(video.textTracks)) placeCues(t, c);
}
