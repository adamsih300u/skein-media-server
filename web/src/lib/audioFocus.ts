// Only one thing plays audio at a time. Whoever starts takes focus, and the
// previous holder is stopped, so a book never talks over an album.
let holder: { name: string; stop: () => void } | undefined;

export function takeFocus(name: string, stop: () => void): void {
  const previous = holder;
  holder = { name, stop };
  if (previous && previous.name !== name) previous.stop();
}
