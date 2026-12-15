import type { ConvertJob } from "../../api/client";
import { episodeCode } from "../../format";

/** The first line of a queue row: show, episode code or air date, then the title. */
export function jobTitle(j: ConvertJob): string {
  if (j.kind !== "episode" || !j.seriesName) return j.name;
  const code = episodeCode({ parentIndexNumber: j.seasonNumber, indexNumber: j.episodeNumber, airDate: j.airDate });
  return [j.seriesName, code, j.name].filter(Boolean).join(" · ");
}
