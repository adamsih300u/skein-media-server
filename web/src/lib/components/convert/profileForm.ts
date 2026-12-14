import type { ConvertProfileInput } from "../../api/client";

export const emptyProfile = (): ConvertProfileInput => ({
  name: "",
  mode: "crf",
  codec: "h265",
  crf: 23,
  languages: [],
  output: "both",
  softwareOnly: false,
});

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
  const langs = p.languages?.length ? `keep ${p.languages.join(", ")}` : "keep all languages";
  return `${how} · ${langs} · ${p.output === "replace" ? "replace original" : "keep both files"}`;
}
