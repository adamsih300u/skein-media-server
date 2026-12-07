// The book player: one audio element playing a book that may be many files,
// as a single timeline. Positions are counted from the start of the whole
// book, which is also what the server saves as the resume point.
import type { Chapter, Item } from "../api/client";
import { listChapters, listItems, reportProgress } from "../api/endpoints";
import { takeFocus } from "../audioFocus";
import { announce } from "../nowPlaying";
import { bindMediaSession } from "../music/mediasession";
import { loudness } from "../playback/loudness.svelte";
import { planSource, seekedUrl } from "../music/source";
import { SAVE_EVERY_MS, SKIP_BACK_MS, SKIP_FORWARD_MS, SPEED_KEY, type SpokenPlayer } from "../spoken";
import { SleepTimer } from "./sleep.svelte";
import { chapterAt, locate, nextSpeed, starts, total, type Span } from "./timeline";

interface Part extends Span {
  id: string;
}

export class BookPlayer implements SpokenPlayer {
  book = $state<Item | undefined>(undefined);
  chapters = $state<Chapter[]>([]);
  paused = $state(true);
  waiting = $state(false);
  error = $state<string | null>(null);
  /** Position in the whole book, in milliseconds. */
  position = $state(0);
  duration = $state(0);
  rate = $state(Number(localStorage.getItem(SPEED_KEY)) || 1);
  readonly sleep = new SleepTimer(
    () => void this.toggle(false),
    () => !this.paused,
  );

  #el = new Audio();
  #parts: Part[] = [];
  #begin: number[] = [];
  #part = 0;
  /** Where a converted stream began inside its file, since it can't be seeked. */
  #base = 0;
  #converted = false;
  #gen = 0;
  #saved = 0;

  constructor() {
    const el = this.#el;
    el.preload = "auto";
    loudness.attach(el);
    el.addEventListener("timeupdate", () => this.#sync());
    el.addEventListener("pause", () => this.#paused(true));
    el.addEventListener("play", () => this.#paused(false));
    el.addEventListener("waiting", () => (this.waiting = true));
    el.addEventListener("playing", () => (this.waiting = false));
    el.addEventListener("ended", () => this.#ended());
    el.addEventListener("error", () => this.book && (this.error = "This book failed to play."));
    addEventListener("pagehide", () => this.#save(true));
  }

  /** The id of the file playing now. */
  get partId(): string | undefined {
    return this.#parts[this.#part]?.id;
  }

  /** The index of the chapter playing now, or -1. */
  get chapter(): number {
    return chapterAt(this.chapters, this.position);
  }

  /** Opens `book` and plays it from `at`, else from the saved position, or from the start. */
  async open(book: Item, fromStart = false, at?: number): Promise<void> {
    if (this.book?.id === book.id && !fromStart) {
      if (at !== undefined) this.seek(at);
      void this.toggle(true);
      return;
    }
    takeFocus("book", () => this.close());
    this.#bindSession();
    this.#save(false);
    const gen = ++this.#gen;
    this.book = book;
    this.error = null;
    this.waiting = true;
    this.paused = true;
    try {
      const [parts, chapters] = await Promise.all([
        listItems({ parentId: book.id, kinds: ["part"], sort: "index", limit: 1000 }),
        listChapters(book.id),
      ]);
      if (gen !== this.#gen) return;
      this.#parts = parts.items.map((p) => ({ id: p.id, durationMs: p.durationMs ?? 0 }));
      this.#begin = starts(this.#parts);
      this.chapters = chapters;
      this.duration = total(this.#parts);
      await this.#load(at ?? (fromStart ? 0 : (book.userData?.positionMs ?? 0)), gen, true);
    } catch (e) {
      if (gen === this.#gen) this.#fail(e);
    }
  }

  async toggle(play = this.paused): Promise<void> {
    if (!this.book) return;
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

  /** Jumps to `ms` in the whole book. */
  seek(ms: number): void {
    const at = locate(this.#parts, ms);
    if (at.index === this.#part && !this.#converted) {
      this.#el.currentTime = at.offsetMs / 1000;
      this.#sync();
    } else void this.#load(ms, this.#gen, !this.paused).catch((e: unknown) => this.#fail(e));
  }

  skip(deltaMs: number): void {
    this.seek(Math.min(Math.max(this.position + deltaMs, 0), this.duration));
  }

  back = (): void => this.skip(-SKIP_BACK_MS);
  forward = (): void => this.skip(SKIP_FORWARD_MS);

  /** To the next or previous chapter; "previous" first returns to the start of this one. */
  chapterStep(direction: 1 | -1): void {
    const now = this.chapter;
    if (direction === 1) {
      const next = this.chapters[now + 1];
      if (next) this.seek(next.startMs);
      return;
    }
    const here = this.chapters[now]?.startMs ?? 0;
    this.seek(this.position - here > 3000 ? here : (this.chapters[now - 1]?.startMs ?? 0));
  }

  cycleSpeed(): void {
    this.setRate(nextSpeed(this.rate));
  }

  setRate(rate: number): void {
    this.rate = rate;
    this.#el.playbackRate = rate;
    localStorage.setItem(SPEED_KEY, String(rate));
  }

  /** Stops and forgets the book, saving where it was. */
  close(): void {
    this.#save(false);
    this.#gen++;
    this.sleep.set(0);
    this.#el.pause();
    this.#el.removeAttribute("src");
    this.#el.load();
    this.book = undefined;
    this.chapters = [];
    this.#parts = [];
    this.position = this.duration = 0;
    this.paused = true;
  }

  /** Loads the file holding `ms` and starts it there. */
  async #load(ms: number, gen: number, autoplay: boolean): Promise<void> {
    const at = locate(this.#parts, ms);
    const part = this.#parts[at.index];
    if (!part) throw new Error("This book has no audio.");
    this.waiting = true;
    const src = await planSource(part.id);
    if (gen !== this.#gen) return;
    this.#part = at.index;
    this.#converted = src.converted;
    this.#base = src.converted ? at.offsetMs : 0;
    const el = this.#el;
    el.src = src.converted ? seekedUrl(src.url, at.offsetMs) : src.url;
    el.playbackRate = this.rate;
    if (!src.converted && at.offsetMs > 0) {
      el.addEventListener("loadedmetadata", () => (el.currentTime = at.offsetMs / 1000), { once: true });
    }
    this.position = (this.#begin[at.index] ?? 0) + at.offsetMs;
    if (autoplay) await this.toggle(true);
    else this.waiting = false;
  }

  #sync(): void {
    this.position = (this.#begin[this.#part] ?? 0) + this.#base + Math.round(this.#el.currentTime * 1000);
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
    const next = this.#part + 1;
    if (next < this.#parts.length) {
      void this.#load(this.#begin[next] ?? 0, this.#gen, true).catch((e: unknown) => this.#fail(e));
      return;
    }
    this.position = this.duration;
    this.#save(false);
  }

  #save(keepalive: boolean): void {
    if (!this.book || this.duration === 0) return;
    this.#saved = Date.now();
    void reportProgress(this.book.id, this.position, keepalive).catch(() => {}); // the next save retries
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
      next: () => this.chapterStep(1),
      prev: () => this.chapterStep(-1),
      seek: (s) => this.seek(s * 1000),
    });
  }
}

export const books = new BookPlayer();

announce(() => {
  const id = books.partId;
  return books.book && id ? { kind: "item", id, positionMs: books.position, durationMs: books.duration, paused: books.paused } : null;
});
