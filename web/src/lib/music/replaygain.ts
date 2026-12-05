// ReplayGain: how loud to play a track so a queue sounds even. Gains are dB
// and peaks are linear, as the server reports them from the file's tags.
import type { MusicInfo } from "../api/client";

export type GainMode = "track" | "album" | "off";
export type ReplayGain = NonNullable<MusicInfo["replayGain"]>;

export const gainModes: readonly GainMode[] = ["track", "album", "off"];

/**
 * The linear factor to apply. The chosen mode's tag wins and the other one
 * stands in when it is missing. A boost never pushes the tagged peak past
 * full scale, so it can't clip. No tags means unchanged.
 */
export function gainFactor(rg: ReplayGain | undefined, mode: GainMode, preampDb = 0): number {
  if (mode === "off" || !rg) return 1;
  const album = mode === "album";
  const db = album ? (rg.albumGain ?? rg.trackGain) : (rg.trackGain ?? rg.albumGain);
  if (db === undefined) return 1;
  const peak = album ? (rg.albumPeak ?? rg.trackPeak) : (rg.trackPeak ?? rg.albumPeak);
  const factor = 10 ** ((db + preampDb) / 20);
  return peak !== undefined && peak > 0 ? Math.min(factor, 1 / peak) : factor;
}

export const gainLabels: Record<GainMode, string> = {
  track: "Track leveling",
  album: "Album leveling",
  off: "Leveling off",
};

/** The mode a click on the leveling button switches to. */
export function nextGainMode(mode: GainMode): GainMode {
  return gainModes[(gainModes.indexOf(mode) + 1) % gainModes.length] ?? "track";
}

const KEY = "skein.replaygain";

export function loadGainMode(): GainMode {
  try {
    const v = localStorage.getItem(KEY);
    return gainModes.find((m) => m === v) ?? "track";
  } catch {
    return "track";
  }
}

export function saveGainMode(mode: GainMode): void {
  try {
    localStorage.setItem(KEY, mode);
  } catch {
    /* storage blocked: the choice just isn't kept */
  }
}
