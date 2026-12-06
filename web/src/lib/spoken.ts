// What the bottom bar needs from a spoken-word player. Audiobooks and
// podcasts both satisfy it, so one bar serves both.
import type { SleepTimer } from "./books/sleep.svelte";

export interface SpokenPlayer {
  readonly paused: boolean;
  readonly waiting: boolean;
  readonly error: string | null;
  /** Milliseconds from the start of the book or episode. */
  readonly position: number;
  readonly duration: number;
  readonly rate: number;
  readonly sleep: SleepTimer;
  toggle(play?: boolean): Promise<void>;
  seek(ms: number): void;
  back(): void;
  forward(): void;
  cycleSpeed(): void;
  close(): void;
}

/** Skips, in milliseconds, shared by every spoken-word player. */
export const SKIP_BACK_MS = 15_000;
export const SKIP_FORWARD_MS = 30_000;
export const SAVE_EVERY_MS = 15_000;
export const SPEED_KEY = "skein.bookspeed";
