// The home page's data, kept for the life of the tab. Returning to Home
// shows the last result at once and refreshes it in the background.
import type { Item, Library } from "./api/client";
import { endRecommendation, latestItems, listLibraries, listRecommendations, resumeItems } from "./api/endpoints";
import { groupRecommendations, type RecommendedTitle } from "./recommendations";

class HomeStore {
  libraries = $state<Library[]>([]);
  resuming = $state<Item[]>([]);
  recommended = $state<RecommendedTitle[]>([]);
  recentMovies = $state<Item[]>([]);
  recentEpisodes = $state<Item[]>([]);
  /** One row for each library that asks for its own. */
  libraryRows = $state<{ id: string; title: string; items: Item[] }[]>([]);
  /** False until the first load finishes; later visits start true. */
  loaded = $state(false);

  async refresh(): Promise<void> {
    const recent = (kind: "movie" | "episode") => latestItems({ kinds: [kind], limit: 24 }).then((p) => p.items);
    const [libraries, resuming, recs, movies, episodes] = await Promise.all([
      listLibraries(),
      resumeItems().then((p) => p.items),
      listRecommendations(),
      recent("movie"),
      recent("episode"),
    ]);
    const rows = await Promise.all(
      libraries
        .filter((l) => l.homeRow)
        .map(async (l) => ({
          id: l.id,
          title: `Recently added in ${l.name}`,
          items: (await latestItems({ libraryId: l.id, limit: 24 })).items,
        })),
    );
    this.libraries = libraries;
    this.libraryRows = rows;
    this.resuming = resuming;
    this.recommended = groupRecommendations(recs);
    this.recentMovies = movies;
    this.recentEpisodes = episodes;
    this.loaded = true;
  }

  /** Dismisses every recommendation behind a card, and drops the card at once. */
  async dismiss(itemId: string): Promise<void> {
    const card = this.recommended.find((r) => r.item.id === itemId);
    if (!card) return;
    this.recommended = this.recommended.filter((r) => r !== card);
    await Promise.all(card.ids.map(endRecommendation));
  }

  /** Forget everything, for sign-out: the next user must not see this one's rows. */
  clear(): void {
    this.libraries = [];
    this.resuming = [];
    this.recommended = [];
    this.recentMovies = [];
    this.recentEpisodes = [];
    this.libraryRows = [];
    this.loaded = false;
  }
}

export const home = new HomeStore();
