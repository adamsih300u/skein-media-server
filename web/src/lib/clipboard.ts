/**
 * Copies text that may still be loading. The clipboard is claimed during the
 * click, which Safari requires. Rejects on plain-http pages, which have none.
 */
export async function copyText(text: Promise<string>): Promise<void> {
  const blob = text.then((t) => new Blob([t], { type: "text/plain" }));
  await navigator.clipboard.write([new ClipboardItem({ "text/plain": blob })]);
}
