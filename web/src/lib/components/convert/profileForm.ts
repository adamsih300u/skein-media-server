import type { ConvertAudio, ConvertProfileInput, ConvertWindow } from "../../api/client";

export type SourceCodec = NonNullable<ConvertProfileInput["sourceCodecs"]>[number];

/** Source codecs the form offers, best first. Mirrors `convert.SourceCodecs`. */
export const sourceLabels: Record<SourceCodec, string> = {
  av1: "AV1",
  hevc: "H.265",
  vp9: "VP9",
  h264: "H.264",
  mpeg4: "MPEG-4",
  vc1: "VC-1",
  mpeg2video: "MPEG-2",
};

const rank: Record<SourceCodec, number> = { av1: 4, hevc: 3, vp9: 3, h264: 2, mpeg4: 1, vc1: 1, mpeg2video: 0 };
const targetRank = { h264: 2, h265: 3, av1: 4 } as const;

/** The codecs that rank below the target: the ones worth converting. Mirrors `convert.DefaultSources`. */
export const defaultSources = (target: keyof typeof targetRank): SourceCodec[] =>
  (Object.keys(sourceLabels) as SourceCodec[]).filter((c) => rank[c] < targetRank[target]);

export type AudioSource = NonNullable<ConvertAudio["sources"]>[number];

export const audioCodecLabels: Record<NonNullable<ConvertAudio["codec"]>, string> = {
  aac: "AAC",
  ac3: "AC-3 (Dolby Digital)",
  eac3: "E-AC-3 (Dolby Digital Plus)",
  opus: "Opus",
};

export const audioSourceLabels: Record<AudioSource, string> = {
  truehd: "TrueHD",
  dts: "DTS",
  ac3: "AC-3",
  eac3: "E-AC-3",
  aac: "AAC",
  flac: "FLAC",
  opus: "Opus",
  mp3: "MP3",
  vorbis: "Vorbis",
};

export const channelLabels: [NonNullable<ConvertAudio["channels"]>, string][] = [
  [0, "Keep"],
  [2, "Stereo"],
  [6, "5.1"],
];

export const heightLabels: [NonNullable<ConvertProfileInput["maxHeight"]>, string][] = [
  [0, "Keep"],
  [1080, "1080p"],
  [720, "720p"],
  [480, "480p"],
];

export const emptyAudio = (): ConvertAudio => ({
  mode: "copy",
  codec: "aac",
  channels: 0,
  kbpsPerChannel: 64,
  keepOriginal: false,
  sources: [],
  dropExtras: false,
});

export const dayNames = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

/** A new window: every night from 01:00 to 06:00. */
export const newWindow = (): ConvertWindow => ({ days: [0, 1, 2, 3, 4, 5, 6], start: "01:00", end: "06:00" });

export const emptyProfile = (): ConvertProfileInput => ({
  name: "",
  mode: "crf",
  codec: "h265",
  crf: 23,
  languages: [],
  output: "both",
  softwareOnly: false,
  sourceCodecs: defaultSources("h265"),
  maxHeight: 0,
  minSavingPercent: 0,
  audio: emptyAudio(),
  schedule: [],
  source: "standard",
  hdr: false,
});

export type SourceType = NonNullable<ConvertProfileInput["source"]>;

/** Source types the form offers (ADR 0088). Mirrors `convert.SourceType`. */
export const sourceTypeLabels: Record<SourceType, string> = {
  standard: "Standard",
  grain: "Film grain",
  animation: "Animation",
};

export const modeLabels: Record<ConvertProfileInput["mode"], string> = {
  copy: "Copy streams into MKV",
  crf: "Encode at a quality (CRF)",
  vmaf: "Encode to a VMAF score",
};

export const codecLabels: Record<NonNullable<ConvertProfileInput["codec"]>, string> = {
  h264: "H.264",
  h265: "H.265",
  av1: "AV1",
};

/** The languages field as a list: codes split on commas or spaces. */
export const parseLanguages = (text: string): string[] =>
  text
    .split(/[\s,]+/)
    .map((l) => l.trim().toLowerCase())
    .filter(Boolean);

/** One line that says what a profile does. */
export function describeProfile(p: ConvertProfileInput): string {
  const how = p.mode === "copy" ? "Copy to MKV" : `${codecLabels[p.codec ?? "h265"]} ${p.mode === "vmaf" ? `VMAF ${p.vmaf ?? ""}` : `CRF ${p.crf ?? ""}`}`;
  const from = p.sourceCodecs?.length ? `from ${p.sourceCodecs.map((c) => sourceLabels[c]).join(", ")}` : "from any codec";
  const langs = p.languages?.length ? `keep ${p.languages.join(", ")}` : "keep all languages";
  const size = p.maxHeight ? ` at most ${p.maxHeight}p` : "";
  const audio = p.audio?.mode === "encode" ? ` · audio ${audioCodecLabels[p.audio.codec ?? "aac"]}${p.audio.keepOriginal ? " + original" : ""}` : "";
  const saving = p.minSavingPercent ? ` · at least ${p.minSavingPercent}% smaller` : "";
  const kind = p.mode !== "copy" && p.source && p.source !== "standard" ? ` · ${sourceTypeLabels[p.source].toLowerCase()}` : "";
  const hdr = p.mode !== "copy" && p.hdr ? " · converts HDR" : "";
  const when = p.schedule?.length ? ` · ${p.schedule.length === 1 ? "1 window" : `${p.schedule.length} windows`}` : "";
  return `${how}${size}${kind}${hdr} ${from} · ${langs}${audio}${saving}${when} · ${p.output === "replace" ? "replace original" : "keep both files"}`;
}
