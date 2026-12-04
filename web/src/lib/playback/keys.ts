import type { Chapter } from "../api/client";
import type { PlayerController } from "./controller.svelte";
import { nextChapter, previousChapter, SKIP_SECONDS } from "./seek";

const ARROW_SECONDS = 5;
const VOLUME_STEP = 0.05;

/**
 * The player's keyboard map. Returns true when the key was ours, so the caller
 * can stop the browser acting on it as well. Sliders and buttons keep the
 * keys they already use.
 */
export function handleKey(e: KeyboardEvent, ctl: PlayerController, chapters: Chapter[]): boolean {
  if (e.ctrlKey || e.metaKey || e.altKey) return false;
  const target = e.target instanceof Element ? e.target : null;
  const onSlider = target?.closest("input, [role=slider]") != null;
  const onButton = target?.closest("button") != null;

  const jump = (t: number | null): void => {
    if (t !== null) ctl.seek(t);
  };
  switch (e.key) {
    case " ":
    case "k":
      if (onButton) return false; // Space presses the focused button
      ctl.toggle();
      return true;
    case "ArrowLeft":
    case "ArrowRight":
      if (onSlider) return false;
      ctl.skip(e.key === "ArrowLeft" ? -ARROW_SECONDS : ARROW_SECONDS);
      return true;
    case "ArrowUp":
    case "ArrowDown":
      if (onSlider) return false;
      ctl.setVolume(ctl.volume + (e.key === "ArrowUp" ? VOLUME_STEP : -VOLUME_STEP));
      return true;
    case "j":
      ctl.skip(-SKIP_SECONDS);
      return true;
    case "l":
      ctl.skip(SKIP_SECONDS);
      return true;
    case "[":
      jump(previousChapter(chapters, ctl.time));
      return true;
    case "]":
      jump(nextChapter(chapters, ctl.time));
      return true;
    case "m":
      ctl.toggleMute();
      return true;
    case "f":
      ctl.toggleFullscreen();
      return true;
    default:
      if (/^[0-9]$/.test(e.key) && !onSlider) {
        ctl.seek((ctl.duration * Number(e.key)) / 10);
        return true;
      }
      return false;
  }
}
