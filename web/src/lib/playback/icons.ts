// Player icon shapes on a 24x24 grid. One table, so every surface that mounts
// the control bar draws the same glyphs.
export interface IconShape {
  d: string;
  /** Solid glyph; the rest are drawn as strokes. */
  solid?: boolean;
}

export const ICONS = {
  copy: { d: "M9 9h11v11H9zM5 15H4V4h11v1" },
  check: { d: "M5 12l5 5 9-10" },
  play: { d: "M7 4.5v15l12-7.5z", solid: true },
  pause: { d: "M7 4h3.5v16H7zM13.5 4H17v16h-3.5z", solid: true },
  previous: { d: "M6 5h2v14H6zM20 5v14L9 12z", solid: true },
  next: { d: "M16 5h2v14h-2zM4 5v14l11-7z", solid: true },
  replay: { d: "M3.5 12a8.5 8.5 0 1 0 3-6.4M3.5 4v4.5H8" },
  forward: { d: "M20.5 12a8.5 8.5 0 1 1-3-6.4M20.5 4v4.5H16" },
  fullscreen: { d: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5" },
  exitFullscreen: { d: "M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5" },
  pip: { d: "M3 6h18v12H3zM12 11h6v4h-6z" },
  airplay: { d: "M6 17H4V5h16v12h-2M12 15l5 6H7z" },
  cast: { d: "M2 8V6a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-6M2 12a9 9 0 0 1 8 8M2 16a5 5 0 0 1 4 4M2 20h.01" },
  captions: { d: "M3 6h18v12H3zM10 10.5a2 2 0 0 0-3 .5v2a2 2 0 0 0 3 .5M17 10.5a2 2 0 0 0-3 .5v2a2 2 0 0 0 3 .5" },
  audio: { d: "M4 14v-4M8 18V6M12 21V3M16 17V7M20 13v-2" },
  bookmark: { d: "M6 3h12v18l-6-4.5L6 21z" },
  wrapped: { d: "M12 3l2.7 5.5 6 .9-4.4 4.2 1 6-5.3-2.8-5.3 2.8 1-6L3.3 9.4l6-.9z" },
  podcasts: { d: "M12 3a3 3 0 0 0-3 3v6a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3zM5 11a7 7 0 0 0 14 0M12 18v3" },
  tv: { d: "M3 7h18v13H3zM8 3l4 4 4-4" },
  more: { d: "M5 12h.01M12 12h.01M19 12h.01" },
  shuffle: { d: "M16 3h5v5M4 20 21 3M21 16v5h-5M15 15l6 6M4 4l5 5" },
  repeat: { d: "M17 2l4 4-4 4M3 11V9a3 3 0 0 1 3-3h15M7 22l-4-4 4-4M21 13v2a3 3 0 0 1-3 3H3" },
} as const satisfies Record<string, IconShape>;

export type IconName = keyof typeof ICONS;
