/** What the item menu says after queuing a title for conversion. */
export function queuedNote({ queued, skipped }: { queued: number; skipped: number }): string {
  const added =
    queued === 0 ? "Nothing new to queue" : queued === 1 ? "Added 1 file to the conversion queue" : `Added ${queued} files to the conversion queue`;
  if (skipped === 0) return queued === 0 ? "Already in the conversion queue" : added;
  const left = skipped === 1 ? "The profile skips 1 file for its codec or HDR" : `The profile skips ${skipped} files for their codec or HDR`;
  return `${added}. ${left}`;
}
