import { castKind, canPip, enterNativeFullscreen, showCastPicker, type CastKind } from "./remote";
import { skip } from "./seek";
import { loadVolume, saveVolume } from "./volume";

const clamp = (n: number, lo: number, hi: number): number => Math.min(Math.max(n, lo), hi);

/**
 * Headless player state. It is the only code that touches the <video> element
 * for transport, volume, fullscreen, picture-in-picture and casting, so any
 * surface (the player, a watch-together view, a mini-player) can mount the same
 * control bar on it.
 */
export class PlayerController {
  paused = $state(true);
  waiting = $state(false);
  time = $state(0);
  duration = $state(0);
  /** End of the buffered range that holds the playhead, in seconds. */
  bufferedEnd = $state(0);
  volume = $state(1);
  muted = $state(false);
  fullscreen = $state(false);
  pip = $state(false);
  pipAvailable = $state(false);
  cast = $state<CastKind | null>(null);

  #video: HTMLVideoElement | undefined;
  #host: HTMLElement | undefined;
  #raf = 0;

  /** Binds to a video; `host` is what goes fullscreen, so the controls come along. Returns the detach. */
  attach(video: HTMLVideoElement, host: HTMLElement): () => void {
    this.#video = video;
    this.#host = host;
    const saved = loadVolume();
    if (saved) {
      video.volume = saved.level;
      video.muted = saved.muted;
    }
    const events: [EventTarget, string, () => void][] = [
      [video, "play", () => this.#onPlayState()],
      [video, "pause", () => this.#onPlayState()],
      [video, "ended", () => this.#onPlayState()],
      [video, "timeupdate", () => this.#readTime()],
      [video, "seeked", () => this.#readTime()],
      [video, "progress", () => this.#readTime()],
      [video, "durationchange", () => this.#readTime()],
      [video, "waiting", () => (this.waiting = true)],
      [video, "playing", () => (this.waiting = false)],
      [video, "canplay", () => (this.waiting = false)],
      [video, "volumechange", () => this.#onVolume()],
      [video, "loadedmetadata", () => this.#readCapabilities()],
      [video, "enterpictureinpicture", () => (this.pip = true)],
      [video, "leavepictureinpicture", () => (this.pip = false)],
      [document, "fullscreenchange", () => (this.fullscreen = document.fullscreenElement === host)],
    ];
    for (const [t, name, fn] of events) t.addEventListener(name, fn);
    this.#onPlayState();
    this.#readTime();
    this.#readCapabilities();
    this.#onVolume(false);
    return () => {
      for (const [t, name, fn] of events) t.removeEventListener(name, fn);
      cancelAnimationFrame(this.#raf);
      this.#video = this.#host = undefined;
    };
  }

  toggle(): void {
    const v = this.#video;
    if (!v) return;
    if (v.paused) v.play().catch(() => {}); // blocked autoplay: the viewer presses play
    else v.pause();
  }

  seek(seconds: number): void {
    const v = this.#video;
    if (!v) return;
    v.currentTime = clamp(seconds, 0, this.duration || seconds);
    this.time = v.currentTime;
  }

  skip(delta: number): void {
    if (this.#video) skip(this.#video, delta);
  }

  setVolume(level: number): void {
    if (!this.#video) return;
    this.#video.volume = clamp(level, 0, 1);
    this.#video.muted = false;
  }

  toggleMute(): void {
    if (this.#video) this.#video.muted = !this.#video.muted;
  }

  toggleFullscreen(): void {
    if (document.fullscreenElement) void document.exitFullscreen();
    else if (this.#host?.requestFullscreen) void this.#host.requestFullscreen().catch(() => {});
    else if (this.#video) enterNativeFullscreen(this.#video);
  }

  togglePip(): void {
    const v = this.#video;
    if (!v) return;
    if (document.pictureInPictureElement) void document.exitPictureInPicture().catch(() => {});
    else void v.requestPictureInPicture().catch(() => {});
  }

  openCast(): void {
    if (this.#video) showCastPicker(this.#video);
  }

  #onPlayState(): void {
    const v = this.#video;
    if (!v) return;
    this.paused = v.paused || v.ended;
    cancelAnimationFrame(this.#raf);
    if (!this.paused) this.#tick();
  }

  // timeupdate is only a few Hz; a frame loop keeps the scrubber smooth.
  #tick = (): void => {
    this.#readTime();
    this.#raf = requestAnimationFrame(this.#tick);
  };

  #readTime(): void {
    const v = this.#video;
    if (!v) return;
    this.time = v.currentTime;
    this.duration = Number.isFinite(v.duration) ? v.duration : 0;
    const b = v.buffered;
    this.bufferedEnd = 0;
    for (let i = 0; i < b.length; i++) {
      if (b.start(i) <= v.currentTime + 0.5 && b.end(i) >= v.currentTime) this.bufferedEnd = b.end(i);
    }
  }

  #onVolume(save = true): void {
    const v = this.#video;
    if (!v) return;
    this.volume = v.volume;
    this.muted = v.muted;
    if (save) saveVolume({ level: v.volume, muted: v.muted });
  }

  #readCapabilities(): void {
    const v = this.#video;
    if (!v) return;
    this.pipAvailable = canPip(v);
    this.cast = castKind(v);
  }
}
