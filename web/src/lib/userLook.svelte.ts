// The signed-in person's look: theme, library chooser and Home layout
// (ADR 0034). The server decides what it means; this holds it and wears the theme.
import type { UserAppearance } from "./api/client";
import { getUserAppearance, setUserAppearance } from "./api/endpoints";
import { appearance } from "./appearance.svelte";

class UserLookStore {
  current = $state<UserAppearance | null>(null);

  /** Tiles until the server says otherwise. */
  get chooser(): UserAppearance["libraryChooser"] {
    return this.current?.libraryChooser ?? "tiles";
  }

  /** Off until the server says otherwise (ADR 0067). */
  get recentlyAddedAll(): boolean {
    return this.current?.recentlyAddedAll ?? false;
  }

  async refresh(): Promise<void> {
    const look = await getUserAppearance().catch(() => null);
    if (look) this.take(look);
  }

  /** Saves the whole look and keeps what the server answers. Throws if it fails. */
  async save(look: UserAppearance): Promise<void> {
    this.take(await setUserAppearance(look));
  }

  /** Forget the look at sign-out, so the next person starts from the server's. */
  clear(): void {
    this.current = null;
    appearance.wear("");
  }

  private take(look: UserAppearance): void {
    this.current = look;
    appearance.wear(look.theme);
  }
}

export const userLook = new UserLookStore();
