// The home page's data, kept for the life of the tab. Returning to Home
// shows the last result at once and refreshes it in the background.
import type { Item, Library } from "./api/client";
import { latestItems, listLibraries, resumeItems } from "./api/endpoints";

class HomeStore {
  libraries = $state<Library[]>([]);
  resuming = $state<Item[]>([]);
  recentMovies = $state<Item[]>([]);
  recentEpisodes = $state<Item[]>([]);
  /** False until the first load finishes; later visits start true. */
  loaded = $state(false);

  async refresh(): Promise<void> {
    const recent = (kind: "movie" | "episode") => latestItems({ kinds: [kind], limit: 24 }).then((p) => p.items);
    [this.libraries, this.resuming, this.recentMovies, this.recentEpisodes] = await Promise.all([
      listLibraries(),
      resumeItems().then((p) => p.items),
      recent("movie"),
      recent("episode"),
    ]);
    this.loaded = true;
  }

  /** Forget everything, for sign-out: the next user must not see this one's rows. */
  clear(): void {
    this.libraries = [];
    this.resuming = [];
    this.recentMovies = [];
    this.recentEpisodes = [];
    this.loaded = false;
  }
}

export const home = new HomeStore();
