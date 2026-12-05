// One audio element on the Web Audio graph. The engine keeps two, so the
// next track can load and be ready while the current one plays out.
export class Deck {
  readonly el = new Audio();
  #node: GainNode | undefined;
  #factor = 1;

  constructor() {
    this.el.preload = "auto";
  }

  /** Routes the element through a gain node, which carries ReplayGain. */
  connect(ctx: AudioContext): void {
    if (this.#node) return;
    this.#node = ctx.createGain();
    this.#node.gain.value = this.#factor;
    ctx.createMediaElementSource(this.el).connect(this.#node).connect(ctx.destination);
  }

  setGain(factor: number): void {
    this.#factor = factor;
    if (this.#node) this.#node.gain.value = factor;
  }

  load(url: string, factor: number): void {
    this.setGain(factor);
    this.el.src = url;
    this.el.load();
  }

  clear(): void {
    this.el.pause();
    this.el.removeAttribute("src");
    this.el.load();
  }
}
