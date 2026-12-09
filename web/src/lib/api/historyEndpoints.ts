// An account's watch history (admin).
import { api, unwrap, type HistoryGroup, type WatchHistory } from "./client";

export const getWatchHistory = async (id: string, group: HistoryGroup, offset = 0): Promise<WatchHistory> =>
  unwrap(await api.GET("/users/{id}/history", { params: { path: { id }, query: { group, offset } } }));
