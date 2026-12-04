// Picture-in-picture and casting. Support differs by browser, so each is asked
// of the element rather than assumed.
interface WebkitVideo extends HTMLVideoElement {
  webkitShowPlaybackTargetPicker?: () => void;
  webkitEnterFullscreen?: () => void;
}
const webkit = (v: HTMLVideoElement): WebkitVideo => v as WebkitVideo;

export type CastKind = "airplay" | "cast";

export function canPip(video: HTMLVideoElement): boolean {
  return document.pictureInPictureEnabled && !video.disablePictureInPicture;
}

/** Which cast button fits this video, or null. Chrome can't cast an MSE (blob) stream. */
export function castKind(video: HTMLVideoElement): CastKind | null {
  if (webkit(video).webkitShowPlaybackTargetPicker) return "airplay";
  if (video.disableRemotePlayback || !("remote" in video) || video.src.startsWith("blob:")) return null;
  return "cast";
}

export function showCastPicker(video: HTMLVideoElement): void {
  const airplay = webkit(video).webkitShowPlaybackTargetPicker;
  if (airplay) airplay.call(video);
  else video.remote.prompt().catch(() => {}); // dismissed, or no device
}

/** iOS only plays fullscreen in its own player, so the element is asked directly. */
export function enterNativeFullscreen(video: HTMLVideoElement): boolean {
  const enter = webkit(video).webkitEnterFullscreen;
  if (!enter) return false;
  enter.call(video);
  return true;
}
