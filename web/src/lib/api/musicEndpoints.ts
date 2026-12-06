// Music API calls: playlists, internet radio, scrobbles and the Subsonic
// app password. Components import these, never raw paths.
import {
  api,
  ensureOk,
  unwrap,
  type MixDetail,
  type MixInfo,
  type Playlist,
  type PlaylistDetail,
  type PlaylistUpdate,
  type Station,
  type StationInput,
  type SubsonicAccess,
} from "./client";

export const listPlaylists = async (): Promise<Playlist[]> => unwrap(await api.GET("/playlists"));

export const getPlaylist = async (id: string): Promise<PlaylistDetail> =>
  unwrap(await api.GET("/playlists/{id}", { params: { path: { id } } }));

export const createPlaylist = async (name: string, itemIds: string[] = []): Promise<Playlist> =>
  unwrap(await api.POST("/playlists", { body: { name, itemIds } }));

export const updatePlaylist = async (id: string, body: PlaylistUpdate): Promise<Playlist> =>
  unwrap(await api.PATCH("/playlists/{id}", { params: { path: { id } }, body }));

export const deletePlaylist = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/playlists/{id}", { params: { path: { id } } }));

export const addToPlaylist = async (id: string, itemIds: string[]): Promise<number> =>
  unwrap(await api.POST("/playlists/{id}/entries", { params: { path: { id } }, body: { itemIds } })).added;

export const removeFromPlaylist = async (id: string, entryId: string): Promise<void> =>
  ensureOk(await api.DELETE("/playlists/{id}/entries/{entryId}", { params: { path: { id, entryId } } }));

/** Today's mixes, built from what you play and like. */
export const listMixes = async (): Promise<MixInfo[]> => unwrap(await api.GET("/mixes"));

/** One mix's tracks. Daily mixes keep their draw through the day. */
export const getMix = async (id: string): Promise<MixDetail> =>
  unwrap(await api.GET("/mixes/{id}", { params: { path: { id } } }));

/** Music like a track, album or artist; a new draw each time. */
export const getRadio = async (id: string): Promise<MixDetail> =>
  unwrap(await api.GET("/items/{id}/radio", { params: { path: { id } } }));

export const listStations = async (): Promise<Station[]> => unwrap(await api.GET("/radio"));

export const createStation = async (body: StationInput): Promise<Station> => unwrap(await api.POST("/radio", { body }));

export const deleteStation = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/radio/{id}", { params: { path: { id } } }));

/** Counts one play; call once per play, after the listener is well into the track. */
export const scrobble = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/items/{id}/scrobble", { params: { path: { id } } }));

export const getSubsonicAccess = async (): Promise<SubsonicAccess> => unwrap(await api.GET("/account/subsonic"));

export const resetSubsonicAccess = async (): Promise<SubsonicAccess> => unwrap(await api.POST("/account/subsonic"));
