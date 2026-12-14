/** What the item menu says after queuing a title for conversion. */
export const queuedNote = (n: number): string =>
  n === 0 ? "Already in the conversion queue" : n === 1 ? "Added 1 file to the conversion queue" : `Added ${n} files to the conversion queue`;
