import type { MediaStream } from "../api/client";

const languages = (() => {
  try {
    return new Intl.DisplayNames(["en"], { type: "language" });
  } catch {
    return null;
  }
})();

function language(code: string | undefined): string {
  if (!code || code === "und") return "Unknown";
  try {
    return languages?.of(code) ?? code;
  } catch {
    return code; // ffprobe's 3-letter code, when the browser has no name for it
  }
}

const CODEC_NAMES: Record<string, string> = {
  eac3: "E-AC-3", ac3: "AC-3", aac: "AAC", dts: "DTS", truehd: "TrueHD", flac: "FLAC", opus: "Opus", mp3: "MP3",
  subrip: "SRT", srt: "SRT", ass: "ASS", ssa: "SSA", mov_text: "MP4 text", webvtt: "WebVTT",
};

const LAYOUTS: Record<number, string> = { 1: "mono", 2: "stereo", 6: "5.1", 8: "7.1" };

/** "English, E-AC-3 5.1 (Commentary)": enough to tell two tracks apart. */
export function trackLabel(s: MediaStream): string {
  const codec = CODEC_NAMES[s.codec] ?? s.codec.toUpperCase();
  const layout = s.channels ? (LAYOUTS[s.channels] ?? `${s.channels}ch`) : "";
  const detail = [codec, layout].filter(Boolean).join(" ");
  const flags = [s.forced ? "forced" : "", s.title ?? ""].filter(Boolean).join(", ");
  return `${language(s.language)}, ${detail}${flags ? ` (${flags})` : ""}`;
}

/** The words of a cue without its markup, one line per row. */
export function cueWords(text: string): string {
  return text.replace(/<[^>]*>/g, "").trim();
}

/**
 * Loads WebVTT text over `video` and returns a function that removes it.
 * The browser keeps time and `oncue` gets the words to show now; the player
 * draws them itself, so one line and two lines share the same bottom edge.
 * The text is fetched with the session header and handed over as a blob,
 * so subtitles don't need a token in the URL.
 */
export function showSubtitle(video: HTMLVideoElement, vtt: string, s: MediaStream, oncue: (text: string) => void): () => void {
  const url = URL.createObjectURL(new Blob([vtt], { type: "text/vtt" }));
  const el = document.createElement("track");
  el.kind = "subtitles";
  el.label = trackLabel(s);
  el.srclang = s.language && s.language.length === 2 ? s.language : "und";
  el.src = url;
  video.append(el);
  el.track.mode = "hidden";
  const update = (): void => oncue(Array.from(el.track.activeCues ?? []).map((c) => cueWords((c as VTTCue).text)).join("\n"));
  el.track.addEventListener("cuechange", update);
  return () => {
    el.track.removeEventListener("cuechange", update);
    el.remove();
    URL.revokeObjectURL(url);
    oncue("");
  };
}
