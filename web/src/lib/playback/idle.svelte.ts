const IDLE_MS = 3000;

/** Whether the player chrome shows: while the viewer is active, then it fades. */
export class Idle {
  awake = $state(true);
  #timer: ReturnType<typeof setTimeout> | undefined;

  wake = (): void => {
    this.awake = true;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.awake = false), IDLE_MS);
  };

  /** A tap on a touch screen: hide the chrome if shown, show it if hidden. */
  toggle = (): void => {
    if (!this.awake) return this.wake();
    clearTimeout(this.#timer);
    this.awake = false;
  };

  stop = (): void => clearTimeout(this.#timer);
}
