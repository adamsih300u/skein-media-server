// The music queue and its two-deck player. While one deck plays, the next
// track loads on the other; just before the end, playback hands over to it,
// so albums play through with no audible gap. ReplayGain rides on each
// deck's gain node. This is the only code that drives the audio elements.
import { scrobble } from "../api/musicEndpoints";
import { takeFocus } from "../audioFocus";
import { announce } from "../nowPlaying";
import { loudness } from "../playback/loudness.svelte";
import { Deck } from "./deck";
import { bindMediaSession, publishNowPlaying } from "./mediasession";
import {
  entryKey,
  insertAfter,
  moveEntry,
  nextIndex,
  removeEntry,
  shuffleAfter,
  skipIndex,
  type QueueEntry,
  type Repeat,
} from "./queue";
import { gainFactor, loadGainMode, saveGainMode, type GainMode } from "./replaygain";
import { resolve, seekedUrl, type Source } from "./source";

/** Hand over to the preloaded deck this many seconds before the end. */
const LEAD_S = 0.12;
const SCROBBLE_CAP_S = 240;

interface Preloaded {
  index: number;
  src: Source;
}

export class MusicEngine {
  queue = $state<QueueEntry[]>([]);
  index = $state(-1);
  paused = $state(true);
  waiting = $state(false);
  time = $state(0);
  duration = $state(0);
  repeat = $state<Repeat>("off");
  shuffle = $state(false);
  gainMode = $state<GainMode>(loadGainMode());
  /** Artist and album of the current entry, as the server's tags give them. */
  line = $state("");
  error = $state<string | null>(null);

  readonly #decks: [Deck, Deck] = [new Deck(), new Deck()];
  #cur = 0;
  #ctx: AudioContext | undefined;
  #src: Source | undefined;
  #pre: Preloaded | undefined;
  #ordered: QueueEntry[] = [];
  #offsetS = 0;
  #scrobbled = false;
  #gen = 0;

  constructor() {
    loudness.attach(...this.#decks.map((d) => d.el));
    this.#decks.forEach((d, i) => {
      const on = (name: string, fn: () => void): void => d.el.addEventListener(name, () => i === this.#cur && fn());
      on("pause", () => (this.paused = true));
      on("play", () => (this.paused = false));
      on("waiting", () => (this.waiting = true));
      on("playing", () => (this.waiting = false));
      on("ended", () => this.#advance());
      on("error", () => (this.error = "This track failed to play."));
    });
    setInterval(() => this.#poll(), 60);
    this.#bindSession();
  }

  /** Media keys and the lock screen drive music; a book takes them while it plays. */
  #bindSession(): void {
    bindMediaSession({
      play: () => void this.toggle(true),
      pause: () => void this.toggle(false),
      next: () => this.next(),
      prev: () => this.prev(),
      seek: (s) => this.seek(s),
    });
  }

  get entry(): QueueEntry | undefined {
    return this.queue[this.index];
  }

  get #deck(): Deck {
    return this.#decks[this.#cur] as Deck;
  }

  get #idle(): Deck {
    return this.#decks[1 - this.#cur] as Deck;
  }

  /** Replace the queue and start at `start`. */
  play(entries: readonly QueueEntry[], start = 0): void {
    const fresh = entries.map((e) => ({ ...e, key: entryKey(e.id) }));
    this.#ordered = fresh;
    const first = fresh[start];
    if (!first) return;
    this.queue = this.shuffle ? shuffleAfter([first, ...fresh.filter((e) => e !== first)], 0) : fresh;
    // Look up by key: `queue` is a reactive proxy, so indexOf(first) would never match the raw object.
    void this.#start(this.queue.findIndex((e) => e.key === first.key));
  }

  /** Add to the end; starts playing when nothing is. */
  enqueue(entries: readonly QueueEntry[]): void {
    const fresh = entries.map((e) => ({ ...e, key: entryKey(e.id) }));
    if (this.index < 0) return this.play(fresh);
    this.#ordered = [...this.#ordered, ...fresh];
    this.queue = [...this.queue, ...fresh];
    this.#repreload();
  }

  /** Put entries right after the playing one; starts playing when nothing is. */
  playNext(entries: readonly QueueEntry[]): void {
    const fresh = entries.map((e) => ({ ...e, key: entryKey(e.id) }));
    if (this.index < 0) return this.play(fresh);
    this.queue = insertAfter(this.queue, this.index, fresh);
    this.#ordered = insertAfter(this.#ordered, Math.max(this.#ordered.findIndex((e) => e.key === this.entry?.key), 0), fresh);
    this.#repreload();
  }

  /** Take one entry out of the queue. Removing the playing one moves on to the next. */
  remove(i: number): void {
    const gone = this.queue[i];
    if (!gone) return;
    const playing = i === this.index;
    const out = removeEntry(this.queue, i, this.index);
    this.#ordered = this.#ordered.filter((e) => e.key !== gone.key);
    if (out.items.length === 0) return this.clear();
    this.queue = out.items;
    if (!playing) {
      this.index = out.index;
      return this.#repreload();
    }
    void this.#start(Math.min(out.index, out.items.length - 1));
  }

  /** Drag-and-drop or arrow reordering. */
  move(from: number, to: number): void {
    const out = moveEntry(this.queue, from, to, this.index);
    this.queue = out.items;
    this.index = out.index;
    if (!this.shuffle) this.#ordered = out.items;
    this.#repreload();
  }

  /** Drop everything after the playing entry. */
  clearUpcoming(): void {
    if (this.index < 0) return;
    this.queue = this.queue.slice(0, this.index + 1);
    this.#ordered = this.#ordered.filter((e) => this.queue.some((q) => q.key === e.key));
    this.#repreload();
  }

  async toggle(play = this.#deck.el.paused): Promise<void> {
    if (this.index < 0) return;
    if (!play) return this.#deck.el.pause();
    this.#audio();
    await this.#deck.el.play().catch(() => {});
  }

  next(): void {
    const to = skipIndex(this.index, this.queue.length, this.repeat);
    if (to !== null) this.#go(to);
  }

  prev(): void {
    if (this.time > 3 || this.index <= 0) this.seek(0);
    else this.#go(this.index - 1);
  }

  jump(i: number): void {
    if (this.queue[i]) void this.#start(i);
  }

  seek(seconds: number): void {
    const s = Math.max(0, seconds);
    if (this.entry?.kind === "station") return;
    if (this.#src?.converted) {
      // Conversions can't be range-seeked: ask the server to start there.
      this.#offsetS = s;
      this.#deck.el.src = seekedUrl(this.#src.url, s * 1000);
      void this.#deck.el.play().catch(() => {});
    } else {
      this.#deck.el.currentTime = s;
    }
    this.time = s;
  }

  cycleRepeat(): void {
    this.repeat = this.repeat === "off" ? "all" : this.repeat === "all" ? "one" : "off";
    this.#repreload();
  }

  toggleShuffle(): void {
    this.shuffle = !this.shuffle;
    const cur = this.entry;
    if (this.index >= 0 && cur) {
      if (this.shuffle) {
        this.queue = shuffleAfter(this.queue, this.index);
      } else {
        this.queue = this.#ordered;
        this.index = Math.max(this.queue.findIndex((e) => e.key === cur.key), 0);
      }
    }
    this.#repreload();
  }

  setGainMode(mode: GainMode): void {
    this.gainMode = mode;
    saveGainMode(mode);
    if (this.#src) this.#deck.setGain(gainFactor(this.#src.replayGain, mode));
    if (this.#pre) this.#idle.setGain(gainFactor(this.#pre.src.replayGain, mode));
  }

  clear(): void {
    this.#gen++;
    for (const d of this.#decks) d.clear();
    this.queue = [];
    this.#ordered = [];
    this.#pre = this.#src = undefined;
    this.index = -1;
    this.paused = true;
    this.time = this.duration = 0;
    this.line = "";
  }

  #audio(): void {
    this.#ctx ??= new AudioContext();
    for (const d of this.#decks) d.connect(this.#ctx);
    void this.#ctx.resume();
  }

  /** Skip to `to`, using the preloaded deck when it holds that entry. */
  #go(to: number): void {
    if (this.#pre?.index === to) this.#swap(this.#pre);
    else void this.#start(to);
  }

  async #start(index: number): Promise<void> {
    const entry = this.queue[index];
    if (!entry) return;
    takeFocus("music", () => this.clear());
    this.#bindSession();
    const gen = ++this.#gen;
    this.#idle.clear();
    this.#pre = undefined;
    this.#show(index, entry);
    this.waiting = true;
    try {
      this.#audio();
      const src = await resolve(entry);
      if (gen !== this.#gen) return;
      this.#src = src;
      this.line = src.line ?? this.line;
      publishNowPlaying(entry, this.line);
      this.#deck.load(src.url, gainFactor(src.replayGain, this.gainMode));
      await this.#deck.el.play();
      this.waiting = false;
      void this.#preload(gen);
    } catch (e) {
      if (gen !== this.#gen || (e instanceof DOMException && e.name === "AbortError")) return;
      this.waiting = false;
      this.paused = true;
      this.error = e instanceof Error ? e.message : String(e);
    }
  }

  #show(index: number, entry: QueueEntry): void {
    this.index = index;
    this.time = this.#offsetS = 0;
    this.duration = (entry.durationMs ?? 0) / 1000;
    this.line = entry.line ?? "";
    this.error = null;
    this.#scrobbled = false;
  }

  /** Load whatever plays next onto the idle deck. */
  async #preload(gen: number): Promise<void> {
    const to = nextIndex(this.index, this.queue.length, this.repeat);
    const entry = to === null ? undefined : this.queue[to];
    if (to === null || !entry || entry.kind !== "track") return;
    try {
      const src = await resolve(entry);
      if (gen !== this.#gen) return;
      this.#idle.load(src.url, gainFactor(src.replayGain, this.gainMode));
      this.#pre = { index: to, src };
    } catch {
      /* the track is resolved again when its turn comes */
    }
  }

  #repreload(): void {
    this.#pre = undefined;
    if (this.index >= 0) void this.#preload(this.#gen);
  }

  /** The current entry ended: go on, or stop at the end of the queue. */
  #advance(): void {
    const to = nextIndex(this.index, this.queue.length, this.repeat);
    if (to === null) {
      this.paused = true;
      this.time = 0;
    } else {
      this.#go(to);
    }
  }

  #swap(pre: Preloaded): void {
    const entry = this.queue[pre.index];
    if (!entry) return;
    const gen = ++this.#gen;
    this.#cur = 1 - this.#cur;
    this.#src = pre.src;
    this.#pre = undefined;
    this.#show(pre.index, entry);
    this.line = pre.src.line ?? this.line;
    publishNowPlaying(entry, this.line);
    this.#deck.el.play().catch(() => void this.#start(pre.index));
    // Give the old deck its last few milliseconds before it is reused.
    setTimeout(() => void this.#preload(gen), 400);
  }

  #poll(): void {
    const el = this.#deck.el;
    if (this.index < 0 || el.paused) return;
    this.time = this.#offsetS + el.currentTime;
    const entry = this.entry;
    if (!this.#scrobbled && entry?.kind === "track" && this.duration > 0 && this.time > Math.min(this.duration / 2, SCROBBLE_CAP_S)) {
      this.#scrobbled = true;
      scrobble(entry.id).catch(() => {});
    }
    const left = Number.isFinite(el.duration) && !this.#src?.converted ? el.duration - el.currentTime : this.duration - this.time;
    if (this.#pre && left > 0 && left <= LEAD_S) this.#advance();
  }
}

export const music = new MusicEngine();

announce(() => {
  const e = music.entry;
  return e
    ? { kind: e.kind === "station" ? "station" : "item", id: e.id, positionMs: music.time * 1000, durationMs: e.kind === "station" ? 0 : Math.round(music.duration * 1000), paused: music.paused }
    : null;
});
