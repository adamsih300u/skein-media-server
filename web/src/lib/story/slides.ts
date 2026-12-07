// Turns a Wrapped response into the slides of the story. Slides with nothing
// to show are left out, so a quiet year gets a short story.
import type { Wrapped, WrappedEntry, WrappedGenre, WrappedInsight } from "../api/client";

export type SlideSpec =
  | { kind: "intro"; year: number }
  | { kind: "total"; minutes: number; plays: number; activeDays: number }
  | { kind: "streak"; days: number; busiest: { date: string; plays: number } | undefined }
  | { kind: "artist"; entry: WrappedEntry }
  | { kind: "tracks"; entries: WrappedEntry[] }
  | { kind: "genres"; genres: WrappedGenre[] }
  | { kind: "screen"; entries: WrappedEntry[] }
  | { kind: "books"; entries: WrappedEntry[] }
  | { kind: "insight"; insight: WrappedInsight }
  | { kind: "summary"; year: number; minutes: number; artist: string | undefined; track: string | undefined; genre: string | undefined };

export type SlideKind = SlideSpec["kind"];

/** How long each kind stays up, in milliseconds. */
export const durationMs: Record<SlideKind, number> = {
  intro: 4000,
  total: 7000,
  streak: 6000,
  artist: 7000,
  tracks: 8000,
  genres: 6500,
  screen: 7000,
  books: 7000,
  insight: 6500,
  summary: 9000,
};

const TOP = 5;

export function buildSlides(w: Wrapped): SlideSpec[] {
  if (w.plays === 0) return [];
  const slides: SlideSpec[] = [{ kind: "intro", year: w.year }];
  slides.push({ kind: "total", minutes: w.minutes, plays: w.plays, activeDays: w.activeDays });
  if (w.longestStreak >= 2 || w.busiestDay) {
    slides.push({ kind: "streak", days: w.longestStreak, busiest: w.busiestDay });
  }
  const artist = w.artists[0];
  if (artist) slides.push({ kind: "artist", entry: artist });
  if (w.tracks.length > 0) slides.push({ kind: "tracks", entries: w.tracks.slice(0, TOP) });
  if (w.genres.length > 0) slides.push({ kind: "genres", genres: w.genres.slice(0, TOP) });
  if (w.screen.length > 0) slides.push({ kind: "screen", entries: w.screen.slice(0, 3) });
  if (w.books.length > 0) slides.push({ kind: "books", entries: w.books.slice(0, TOP) });
  slides.push(...w.insights.map((insight): SlideSpec => ({ kind: "insight", insight })));
  slides.push({ kind: "summary", year: w.year, minutes: w.minutes, artist: artist?.name, track: w.tracks[0]?.name, genre: w.genres[0]?.name });
  return slides;
}

export const durationsOf = (slides: readonly SlideSpec[]): number[] => slides.map((s) => durationMs[s.kind]);
