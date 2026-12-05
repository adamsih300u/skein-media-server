// The signed-in user's bookmarks in one book at a time: the book page lists
// them and the player bar adds to them, so both share this one copy.
import type { Bookmark } from "../api/client";
import { addBookmark, listBookmarks, removeBookmark } from "../api/endpoints";

class BookmarkStore {
  bookId = $state<string | undefined>(undefined);
  list = $state<Bookmark[]>([]);

  async load(bookId: string): Promise<void> {
    if (this.bookId !== bookId) this.list = [];
    this.bookId = bookId;
    const list = await listBookmarks(bookId);
    if (this.bookId === bookId) this.list = list;
  }

  /** Saves `positionMs` of `bookId`, keeping the list in book order. */
  async add(bookId: string, positionMs: number, title: string): Promise<void> {
    const made = await addBookmark(bookId, positionMs, title);
    if (this.bookId !== bookId) return;
    this.list = [...this.list, made].sort((a, b) => a.positionMs - b.positionMs);
  }

  async remove(id: string): Promise<void> {
    await removeBookmark(id);
    this.list = this.list.filter((b) => b.id !== id);
  }
}

export const bookmarks = new BookmarkStore();
