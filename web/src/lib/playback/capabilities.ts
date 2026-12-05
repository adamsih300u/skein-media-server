// What this browser can play directly. The server compares the answer with
// each file's streams (internal/playback), so nothing here knows about
// files: it only reports containers, codecs and limits, in ffprobe's names.
import type { CodecLimit, CodecProfile, PlaybackCaps } from "../api/client";

/** Asks whether a codec string plays inside a container MIME type. */
export type Supports = (kind: "video" | "audio", mime: string, codecs: string) => boolean | Promise<boolean>;

interface VideoCodec {
  name: string;
  /** Bit depth, with the codec strings that stand for it (browsers differ on hvc1/hev1). */
  tests: [depth: number, codecs: string[]][];
}

const VIDEO: VideoCodec[] = [
  { name: "h264", tests: [[8, ["avc1.640028"]], [10, ["avc1.6e0028"]]] },
  { name: "hevc", tests: [[8, ["hvc1.1.6.L120.90", "hev1.1.6.L120.90"]], [10, ["hvc1.2.4.L120.90", "hev1.2.4.L120.90"]]] },
  { name: "vp9", tests: [[8, ["vp09.00.10.08"]], [10, ["vp09.02.10.10"]]] },
  { name: "av1", tests: [[8, ["av01.0.08M.08"]], [10, ["av01.0.08M.10"]]] },
  { name: "vp8", tests: [[8, ["vp8"]]] },
];

const AUDIO: [name: string, codec: string][] = [
  ["aac", "mp4a.40.2"],
  ["mp3", "mp3"],
  ["opus", "opus"],
  ["flac", "flac"],
  ["vorbis", "vorbis"],
  ["ac3", "ac-3"],
  ["eac3", "ec-3"],
];

/**
 * Containers, with the MIME types to try for each. Chromium plays Matroska
 * through its WebM demuxer and answers only for `video/webm`, so both are tried.
 */
const CONTAINERS: [name: string, mimes: string[]][] = [
  ["mp4", ["video/mp4"]],
  ["webm", ["video/webm"]],
  ["matroska", ["video/x-matroska", "video/webm"]],
];

/** Audio-only files: the container's name as the server spells it, its MIME type, and the codecs to try. */
const AUDIO_FILES: [container: string, mime: string, codecs: [name: string, codec: string][]][] = [
  ["flac", "audio/flac", [["flac", "flac"]]],
  ["mp3", "audio/mpeg", [["mp3", "mp3"]]],
  ["m4a", "audio/mp4", [["aac", "mp4a.40.2"], ["alac", "alac"]]],
  ["aac", "audio/aac", [["aac", "mp4a.40.2"]]],
  ["ogg", "audio/ogg", [["vorbis", "vorbis"], ["opus", "opus"], ["flac", "flac"]]],
  ["opus", "audio/ogg", [["opus", "opus"]]],
  ["wav", "audio/wav", [["pcm_s16le", "1"], ["pcm_s24le", "1"]]],
];

/** Builds the capability report from any `supports` function, so it can be tested without a browser. */
export async function buildCapabilities(supports: Supports): Promise<PlaybackCaps> {
  const anyOf = async (kind: "video" | "audio", mimes: string[], codecs: string[]): Promise<boolean> => {
    for (const mime of mimes) for (const c of codecs) if (await supports(kind, mime, c)) return true;
    return false;
  };

  const bestDepth = new Map<string, number>();
  const profiles: CodecProfile[] = [];
  for (const [container, mimes] of CONTAINERS) {
    const video: string[] = [];
    for (const v of VIDEO) {
      for (const [depth, codecs] of v.tests) {
        if (!(await anyOf("video", mimes, codecs))) continue;
        if (!video.includes(v.name)) video.push(v.name);
        bestDepth.set(v.name, Math.max(bestDepth.get(v.name) ?? 0, depth));
      }
    }
    const audio: string[] = [];
    for (const [name, codec] of AUDIO) if (await anyOf("audio", mimes, [codec])) audio.push(name);
    if (video.length > 0) profiles.push({ container, video, audio });
  }

  // Music files play as they are, when the browser knows the format.
  for (const [container, mime, codecs] of AUDIO_FILES) {
    const audio: string[] = [];
    for (const [name, codec] of codecs) if (await supports("audio", mime, codec)) audio.push(name);
    if (audio.length > 0) profiles.push({ container, video: [], audio });
  }

  // A codec that plays 8-bit but not 10-bit (most H.264 decoders) gets a cap.
  const limits: CodecLimit[] = VIDEO.filter((v) => bestDepth.get(v.name) === 8).map((v) => ({
    codec: v.name,
    maxBitDepth: 8,
  }));
  return { profiles, limits };
}

/**
 * The browser's own answer. Container support comes from canPlayType; the
 * decoder is double-checked with the Media Capabilities API where there is
 * one, which knows about missing hardware decoders (HEVC on many PCs).
 */
function browserSupports(): Supports {
  const el = document.createElement("video");
  const decoders = new Map<string, Promise<boolean>>();

  const decodes = (codecs: string): Promise<boolean> => {
    const cached = decoders.get(codecs);
    if (cached) return cached;
    // Judge the decoder in the container it is usually found in, so a quirk
    // of one container's MIME type can't veto a codec.
    const contentType = `${codecs === "vp8" ? "video/webm" : "video/mp4"}; codecs="${codecs}"`;
    const result = navigator.mediaCapabilities
      ? navigator.mediaCapabilities
          .decodingInfo({ type: "file", video: { contentType, width: 1920, height: 1080, bitrate: 8_000_000, framerate: 24 } })
          .then((info) => info.supported)
          .catch(() => true) // an unknown type isn't a veto
      : Promise.resolve(true);
    decoders.set(codecs, result);
    return result;
  };

  return async (kind, mime, codecs) => {
    if (el.canPlayType(`${mime}; codecs="${codecs}"`) === "") return false;
    return kind === "video" ? decodes(codecs) : true;
  };
}

let cached: Promise<PlaybackCaps> | undefined;

/** This browser's capabilities, worked out once per page load. */
export function browserCapabilities(): Promise<PlaybackCaps> {
  cached ??= buildCapabilities(browserSupports());
  return cached;
}
