// Live TV API calls. Components import these, never raw paths.
import { api, ensureOk, unwrap, type LiveChannelPatch, type LiveFeed, type LiveFeedInput, type LiveGuide, type LiveLineup, type LiveSession } from "./client";

/** Throws ApiError 403 when Live TV is off for your account. */
export const getLiveGuide = async (hours = 4): Promise<LiveGuide> =>
  unwrap(await api.GET("/livetv/guide", { params: { query: { hours } } }));

export const playLiveChannel = async (id: string): Promise<LiveSession> =>
  unwrap(await api.POST("/livetv/channels/{id}/play", { params: { path: { id } } }));

/** `keepalive` lets it finish as the page closes, so the tuner is freed. */
export const stopLiveSession = async (session: string): Promise<void> =>
  ensureOk(await api.DELETE("/livetv/sessions/{session}", { params: { path: { session } }, keepalive: true }));

export const liveLogoUrl = (id: string): string => `/api/v1/livetv/channels/${id}/logo`;

export const listLiveFeeds = async (): Promise<LiveFeed[]> => unwrap(await api.GET("/livetv/feeds"));

export const createLiveFeed = async (body: LiveFeedInput): Promise<LiveFeed> =>
  unwrap(await api.POST("/livetv/feeds", { body }));

export const deleteLiveFeed = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/livetv/feeds/{id}", { params: { path: { id } } }));

export const refreshLiveFeeds = async (): Promise<void> => ensureOk(await api.POST("/livetv/feeds/refresh"));

export const listLiveChannels = async (): Promise<LiveLineup> => unwrap(await api.GET("/livetv/channels"));

export const updateLiveChannel = async (id: string, body: LiveChannelPatch): Promise<void> =>
  ensureOk(await api.PATCH("/livetv/channels/{id}", { params: { path: { id } }, body }));
