// Podcast API calls. Components import these, never raw paths.
import { api, ApiError, ensureOk, unwrap, withStreamToken, type Podcast, type PodcastEpisode } from "./client";

/** The podcasts you follow. Throws ApiError 403 when podcasts are off for your account. */
export const listPodcasts = async (): Promise<Podcast[]> => unwrap(await api.GET("/podcasts"));

/** Follows a feed; the server fetches it first, so a bad address fails here. */
export const followPodcast = async (url: string, keepLatest?: number): Promise<Podcast> =>
  unwrap(await api.POST("/podcasts", { body: keepLatest === undefined ? { url } : { url, keepLatest } }));

export const getPodcast = async (id: string): Promise<Podcast> =>
  unwrap(await api.GET("/podcasts/{id}", { params: { path: { id } } }));

/** Changes how many recent episodes the server keeps downloaded for you. */
export const setPodcastKeep = async (id: string, keepLatest: number): Promise<Podcast> =>
  unwrap(await api.PATCH("/podcasts/{id}", { params: { path: { id } }, body: { keepLatest } }));

export const unfollowPodcast = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/podcasts/{id}", { params: { path: { id } } }));

export const listPodcastEpisodes = async (id: string, offset = 0, limit = 50): Promise<PodcastEpisode[]> =>
  unwrap(await api.GET("/podcasts/{id}/episodes", { params: { path: { id }, query: { offset, limit } } }));

/** Saves your place; `keepalive` lets it finish as the page closes. */
export const setPodcastProgress = async (id: string, positionMs: number, played = false, keepalive = false): Promise<void> =>
  ensureOk(await api.PUT("/podcast-episodes/{id}/progress", { params: { path: { id } }, body: { positionMs, played }, keepalive }));

/** Where an audio element fetches an episode; the server downloads it first if it must. */
export const podcastAudioUrl = (id: string): string => withStreamToken(`/api/v1/podcast-episodes/${id}/audio`);

/** True when podcasts are switched on for this account. */
export async function podcastsEnabled(): Promise<boolean> {
  try {
    await listPodcasts();
    return true;
  } catch (e) {
    if (e instanceof ApiError && e.status === 403) return false;
    throw e;
  }
}
