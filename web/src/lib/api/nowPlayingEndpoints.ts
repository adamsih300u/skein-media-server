// Telling the server what this browser is playing, and the admin's list.
import { api, ensureOk, unwrap, type ActiveStream, type NowPlayingReport } from "./client";

export const reportNowPlaying = async (body: NowPlayingReport, keepalive = false): Promise<void> =>
  ensureOk(await api.PUT("/me/now-playing", { body, keepalive }));

export const stopNowPlaying = async (id: string, keepalive = false): Promise<void> =>
  ensureOk(await api.DELETE("/me/now-playing", { params: { query: { id } }, keepalive }));

export const listNowPlaying = async (): Promise<ActiveStream[]> => unwrap(await api.GET("/now-playing"));
