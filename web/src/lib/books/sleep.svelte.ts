// A sleep timer: counts down only while the book is playing, then stops it.
import { nextSleep } from "./timeline";

export class SleepTimer {
  /** The chosen length in minutes; 0 is off. */
  minutes = $state(0);
  /** Milliseconds left of it. */
  left = $state(0);

  #last = 0;
  #tick: ReturnType<typeof setInterval> | undefined;
  readonly #stop: () => void;
  readonly #playing: () => boolean;

  constructor(stop: () => void, playing: () => boolean) {
    this.#stop = stop;
    this.#playing = playing;
  }

  set(minutes: number): void {
    this.minutes = minutes;
    this.left = minutes * 60_000;
    this.arm();
  }

  cycle(): void {
    this.set(nextSleep(this.minutes));
  }

  /** Starts counting; the player calls it whenever playback begins. */
  arm(): void {
    this.disarm();
    if (this.left <= 0 || !this.#playing()) return;
    this.#last = Date.now();
    this.#tick = setInterval(() => this.#count(), 1000);
  }

  disarm(): void {
    clearInterval(this.#tick);
  }

  #count(): void {
    const now = Date.now();
    this.left = Math.max(this.left - (now - this.#last), 0);
    this.#last = now;
    if (this.left > 0) return;
    this.disarm();
    this.minutes = 0;
    this.#stop();
  }
}
