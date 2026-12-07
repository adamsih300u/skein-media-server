// One volume and mute for every audio player, and the same one the video
// player uses: a change in any of them is heard in all.
import { loadVolume, saveVolume, watchVolume, type Volume } from "./volume";

export class Loudness {
  level = $state(1);
  muted = $state(false);
  readonly #elements: HTMLMediaElement[] = [];

  constructor() {
    const saved = loadVolume();
    if (saved) this.#take(saved);
    watchVolume((v) => this.#take(v));
  }

  /** Keeps these elements at the shared volume from now on. */
  attach(...elements: HTMLMediaElement[]): void {
    this.#elements.push(...elements);
    this.#take({ level: this.level, muted: this.muted });
  }

  set = (level: number): void => saveVolume({ level: Math.min(Math.max(level, 0), 1), muted: false });
  toggleMute = (): void => saveVolume({ level: this.level, muted: !this.muted });

  #take({ level, muted }: Volume): void {
    this.level = level;
    this.muted = muted;
    for (const el of this.#elements) {
      el.volume = level;
      el.muted = muted;
    }
  }
}

export const loudness = new Loudness();
