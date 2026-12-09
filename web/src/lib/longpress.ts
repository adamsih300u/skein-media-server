/** Fires on a touch held in place, where phones and tablets have no right click. */
export interface LongPress {
  onlongpress: (x: number, y: number) => void;
}

const HOLD_MS = 500;
const SLOP_PX = 10;

export function longpress(node: HTMLElement, options: LongPress): { update: (o: LongPress) => void; destroy: () => void } {
  let current = options;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let startX = 0;
  let startY = 0;

  const cancel = (): void => {
    clearTimeout(timer);
    timer = undefined;
  };
  // The release after a hold would follow the link, so swallow that one click.
  const swallowClick = (): void => {
    const stop = (e: Event): void => e.preventDefault();
    node.addEventListener("click", stop, { once: true, capture: true });
    setTimeout(() => node.removeEventListener("click", stop, { capture: true }), 600);
  };

  const down = (e: PointerEvent): void => {
    if (e.pointerType !== "touch") return;
    startX = e.clientX;
    startY = e.clientY;
    cancel();
    timer = setTimeout(() => {
      timer = undefined;
      swallowClick();
      current.onlongpress(startX, startY);
    }, HOLD_MS);
  };
  const move = (e: PointerEvent): void => {
    if (timer && Math.hypot(e.clientX - startX, e.clientY - startY) > SLOP_PX) cancel();
  };

  node.addEventListener("pointerdown", down);
  node.addEventListener("pointermove", move);
  node.addEventListener("pointerup", cancel);
  node.addEventListener("pointercancel", cancel);
  return {
    update: (o) => (current = o),
    destroy: () => {
      cancel();
      node.removeEventListener("pointerdown", down);
      node.removeEventListener("pointermove", move);
      node.removeEventListener("pointerup", cancel);
      node.removeEventListener("pointercancel", cancel);
    },
  };
}
