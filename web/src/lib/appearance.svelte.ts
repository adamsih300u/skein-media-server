// The server's chosen theme and tile style. The palettes come from the API,
// so a new theme needs no web change. The last answer is kept in
// localStorage and applied before the first paint, so a themed server
// doesn't flash the default colors.
import type { Appearance, Palette, Theme, TileStyle } from "./api/client";
import { getAppearance, setAppearance } from "./api/endpoints";

const KEY = "skein.appearance";
const OWN_KEY = "skein.theme";

/** Palette keys that become CSS custom properties; `tiles` is read directly. */
const CSS_VARS: Record<Exclude<keyof Palette, "tiles">, string> = {
  bg: "--bg",
  panel: "--panel",
  line: "--line",
  text: "--text",
  muted: "--muted",
  accent: "--accent",
  accentText: "--accent-text",
};

function cached(): Appearance | null {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? (JSON.parse(raw) as Appearance) : null;
  } catch {
    return null;
  }
}

class AppearanceStore {
  current = $state<Appearance | null>(cached());
  /** The signed-in person's theme (ADR 0034); empty means the server's. */
  own = $state<string>(localStorage.getItem(OWN_KEY) ?? "");

  /** The active theme, if the server has answered at least once. */
  get theme(): Theme | undefined {
    const a = this.current;
    return a?.themes.find((t) => t.id === this.own) ?? a?.themes.find((t) => t.id === a.settings.theme);
  }

  /** Wear the person's own theme, or the server's when `id` is empty. */
  wear(id: string): void {
    this.own = id;
    if (id) localStorage.setItem(OWN_KEY, id);
    else localStorage.removeItem(OWN_KEY);
    this.apply();
  }

  get tiles(): TileStyle {
    return this.current?.settings.libraryTiles ?? "posters";
  }

  /** Apply what was cached, then fetch the server's current answer. */
  async init(): Promise<void> {
    this.apply();
    try {
      this.take(await getAppearance());
    } catch {
      // Offline or server down: keep the cached look.
    }
  }

  async save(settings: Appearance["settings"]): Promise<void> {
    this.take(await setAppearance(settings));
  }

  private take(a: Appearance): void {
    this.current = a;
    localStorage.setItem(KEY, JSON.stringify(a));
    this.apply();
  }

  private apply(): void {
    const style = document.documentElement.style;
    const palette = this.theme?.palette;
    for (const [key, name] of Object.entries(CSS_VARS)) {
      if (palette) style.setProperty(name, palette[key as keyof typeof CSS_VARS]);
      else style.removeProperty(name);
    }
  }
}

export const appearance = new AppearanceStore();
