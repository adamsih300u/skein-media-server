// The signed-in user's own settings, shared so the header, Home and the
// Account page agree. The server decides what a setting means; this only holds it.
import type { Preferences } from "./api/client";
import { getPreferences, setPreferences } from "./api/endpoints";

class PreferencesStore {
  current = $state<Preferences | null>(null);

  /** Wrapped is hidden until the server says it is on. */
  get wrapped(): boolean {
    return this.current?.wrapped ?? false;
  }

  async refresh(): Promise<void> {
    this.current = await getPreferences().catch(() => null);
  }

  /** Saves a change and keeps what the server answers. Throws if it fails. */
  async save(change: Partial<Preferences>): Promise<void> {
    if (!this.current) throw new Error("Settings are not loaded yet.");
    this.current = await setPreferences({ ...this.current, ...change });
  }
}

export const preferences = new PreferencesStore();
