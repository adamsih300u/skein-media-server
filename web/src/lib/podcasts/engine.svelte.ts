// The podcast player: one audio element playing one episode. It shares the
// sleep timer, speed and bottom bar with the book player, and like it saves
// your place every few seconds.
import type { Podcast, PodcastEpisode } from "../api/client";
import { podcastAudioUrl, setPodcastProgress } from "../api/podcastEndpoints";
import { takeFocus } from "../audioFocus";
import { announce } from "../nowPlaying";
import { SleepTimer } from "../books/sleep.svelte";
import { nextSpeed } from "../books/timeline";
import { bindMediaSession } from "../music/mediasession";
import { loudness } from "../playback/loudness.svelte";
import { SAVE_EVERY_MS, SKIP_BACK_MS, SKIP_FORWARD_MS, SPEED_KEY, type SpokenPlayer } from "../spoken";

export class PodcastPlayer implements SpokenPlayer {
  feed = $state<Podcast | undefined>(undefined);
  episode = $state<PodcastEpisode | undefined>(undefined);
  paused = $state(true);
  waiting = $state(false);
  error = $state<string | null>(null);
  position = $state(0);
  duration = $state(0);
  rate = $state(Number(localStorage.getItem(SPEED_KEY)) || 1);
  readonly sleep = new SleepTimer(
    () => void this.toggle(false),
    () => !this.paused,
  );

  #el = new Audio();
  #saved = 0;

  constructor() {
    const el = this.#el;
    el.preload = "auto";
    loudness.attach(el);
    el.addEventListener("loadedmetadata", () => this.#measured());
    el.addEventListener("timeupdate", () => this.#sync());
    el.addEventListener("pause", () => this.#paused(true));
    el.addEventListener("play", () => this.#paused(false));
    el.addEventListener("waiting", () => (this.waiting = true));
    el.addEventListener("playing", () => (this.waiting = false));
    el.addEventListener("ended", () => this.#ended());
    el.addEventListener("error", () => this.episode && (this.error = "This episode failed to play."));
    addEventListener("pagehide", () => this.#save(true));
  }

  /** Plays `episode` of `feed` from where you left off (or the start, if it was finished). */
  async open(feed: Podcast, episode: PodcastEpisode): Promise<void> {
    if (this.episode?.id === episode.id) {
      void this.toggle(true);
      return;
    }
    takeFocus("podcast", () => this.close());
    this.#bindSession();
    this.#save(false);
    const el = this.#el;
    this.feed = feed;
    this.episode = episode;
    this.error = null;
    this.waiting = true;
    this.duration = episode.durationMs;
    const start = episode.played ? 0 : episode.positionMs;
    this.position = start;
    el.src = podcastAudioUrl(episode.id);
    el.playbackRate = this.rate;
    if (start > 0) el.addEventListener("loadedmetadata", () => (el.currentTime = start / 1000), { once: true });
    await this.toggle(true);
  }

  async toggle(play = this.paused): Promise<void> {
    if (!this.episode) return;
    if (!play) {
      this.#el.pause();
      return;
    }
    try {
      await this.#el.play();
    } catch (e) {
      if (!(e instanceof DOMException && e.name === "AbortError")) this.#fail(e);
    }
  }

  seek(ms: number): void {
    this.#el.currentTime = Math.max(ms, 0) / 1000;
    this.#sync();
  }

  skip(deltaMs: number): void {
    this.seek(Math.min(Math.max(this.position + deltaMs, 0), this.duration || this.position + deltaMs));
  }

  back = (): void => this.skip(-SKIP_BACK_MS);
  forward = (): void => this.skip(SKIP_FORWARD_MS);

  cycleSpeed(): void {
    this.rate = nextSpeed(this.rate);
    this.#el.playbackRate = this.rate;
    localStorage.setItem(SPEED_KEY, String(this.rate));
  }

  /** Stops and forgets the episode, saving where it was. */
  close(): void {
    this.#save(false);
    this.sleep.set(0);
    this.#el.pause();
    this.#el.removeAttribute("src");
    this.#el.load();
    this.feed = this.episode = undefined;
    this.position = this.duration = 0;
    this.paused = true;
  }

  /** The file knows its length better than the feed does. */
  #measured(): void {
    const d = this.#el.duration;
    if (Number.isFinite(d) && d > 0) this.duration = Math.round(d * 1000);
  }

  #sync(): void {
    this.position = Math.round(this.#el.currentTime * 1000);
    if (!this.paused && Date.now() - this.#saved > SAVE_EVERY_MS) this.#save(false);
  }

  #paused(paused: boolean): void {
    this.paused = paused;
    if (paused) {
      this.sleep.disarm();
      this.#save(false);
    } else this.sleep.arm();
  }

  #ended(): void {
    this.position = this.duration;
    this.#save(false);
  }

  #save(keepalive: boolean): void {
    if (!this.episode || this.duration === 0) return;
    this.#saved = Date.now();
    void setPodcastProgress(this.episode.id, this.position, false, keepalive).catch(() => {}); // the next save retries
  }

  #fail(e: unknown): void {
    this.waiting = false;
    this.paused = true;
    this.error = e instanceof Error ? e.message : String(e);
  }

  #bindSession(): void {
    bindMediaSession({
      play: () => void this.toggle(true),
      pause: () => void this.toggle(false),
      next: this.forward,
      prev: this.back,
      seek: (s) => this.seek(s * 1000),
    });
  }
}

export const podcasts = new PodcastPlayer();

announce(() => {
  const e = podcasts.episode;
  return e ? { kind: "episode", id: e.id, positionMs: podcasts.position, durationMs: podcasts.duration, paused: podcasts.paused } : null;
});
