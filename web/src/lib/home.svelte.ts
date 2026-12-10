// The home page's data, kept for the life of the tab. Returning to Home
// shows the last result at once and refreshes it in the background.
import type { Item, Library } from "./api/client";
import { continueItems, dismissContinue, endRecommendation, latestItems, listLibraries, listRecommendations } from "./api/endpoints";
import { groupRecommendations, type RecommendedTitle } from "./recommendations";

class HomeStore {
  libraries = $state<Library[]>([]);
  /** Continue watching, in the server's order, with the line under each card. */
  resuming = $state<Item[]>([]);
  resumingCaptions = $state<Record<string, string>>({});
  /** The server's 16:9 picture tag for each Continue watching card, by item id. */
  resumingCards = $state<Record<string, string>>({});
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
      continueItems(),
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
    this.resuming = resuming.items;
    this.resumingCaptions = resuming.captions;
    this.resumingCards = resuming.cards;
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

  /** Sets a title or show aside in Continue watching, and drops its card at once. */
  async dismissResuming(itemId: string): Promise<void> {
    const before = this.resuming;
    this.resuming = before.filter((i) => i.id !== itemId);
    try {
      await dismissContinue(itemId);
    } catch (e) {
      this.resuming = before; // the server kept it, so the card stays
      throw e;
    }
  }

  /** Forget everything, for sign-out: the next user must not see this one's rows. */
  clear(): void {
    this.libraries = [];
    this.resuming = [];
    this.resumingCaptions = {};
    this.resumingCards = {};
    this.recommended = [];
    this.recentMovies = [];
    this.recentEpisodes = [];
    this.libraryRows = [];
    this.loaded = false;
  }
}

export const home = new HomeStore();
