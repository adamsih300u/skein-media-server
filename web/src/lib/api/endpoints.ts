// One function per API call the UI makes. Components import these, never
// raw paths, so a contract change surfaces as a type error in one file.
import {
  api,
  ensureOk,
  unwrap,
  type Extra,
  type ItemDetail,
  type ItemPage,
  type Library,
  type LibraryKind,
  type LibraryOptions,
  type LibraryOptionsPatch,
  type LatestItemsQuery,
  type ListItemsQuery,
  type Account,
  type AccountPatch,
  type NewAccount,
  type PlaybackCaps,
  type PlaybackPlan,
  type Session,
  type UserData,
  type SystemInfo,
  type User,
} from "./client";
import { deviceId, deviceName } from "../device";

export const getSystemInfo = async (): Promise<SystemInfo> => unwrap(await api.GET("/system/info"));

export const getSetupState = async (): Promise<boolean> =>
  unwrap(await api.GET("/setup")).needsSetup;

export const completeSetup = async (setupCode: string, username: string, pw: string): Promise<Session> =>
  unwrap(
    await api.POST("/setup", {
      body: { setupCode, username, password: pw, deviceId: deviceId(), deviceName: deviceName() },
    }),
  );

export const login = async (username: string, password: string): Promise<Session> =>
  unwrap(
    await api.POST("/auth/login", {
      body: { username, password, deviceId: deviceId(), deviceName: deviceName() },
    }),
  );

export const logout = async (): Promise<void> => ensureOk(await api.POST("/auth/logout"));

export const getMe = async (): Promise<User> => unwrap(await api.GET("/users/me"));

export const listLibraries = async (): Promise<Library[]> => unwrap(await api.GET("/libraries"));

export const createLibrary = async (
  name: string,
  kind: LibraryKind,
  paths: string[],
): Promise<Library> => unwrap(await api.POST("/libraries", { body: { name, kind, paths } }));

export const scanLibrary = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/libraries/{id}/scan", { params: { path: { id } } }));

export const getLibraryOptions = async (id: string): Promise<LibraryOptions> =>
  unwrap(await api.GET("/libraries/{id}/options", { params: { path: { id } } }));

export const updateLibraryOptions = async (id: string, body: LibraryOptionsPatch): Promise<LibraryOptions> =>
  unwrap(await api.PATCH("/libraries/{id}/options", { params: { path: { id } }, body }));

export const refreshLibraryArt = async (id: string, force: boolean): Promise<void> =>
  ensureOk(await api.POST("/libraries/{id}/refresh-art", { params: { path: { id }, query: { force } } }));

export const listItems = async (query: ListItemsQuery): Promise<ItemPage> =>
  unwrap(await api.GET("/items", { params: { query } }));

/** Recently added, with several new episodes of a show folded into one tile. */
export const latestItems = async (query: LatestItemsQuery = {}): Promise<ItemPage> =>
  unwrap(await api.GET("/items/latest", { params: { query } }));

export const getItem = async (id: string): Promise<ItemDetail> =>
  unwrap(await api.GET("/items/{id}", { params: { path: { id } } }));

/** A movie's trailers and other bonus videos, trailers first. */
export const listItemExtras = async (id: string): Promise<Extra[]> =>
  unwrap(await api.GET("/items/{id}/extras", { params: { path: { id } } }));

/** How to play an item or extra here: direct, or why not. */
export const planPlayback = async (id: string, capabilities: PlaybackCaps): Promise<PlaybackPlan> =>
  unwrap(await api.POST("/items/{id}/playback", { params: { path: { id } }, body: { capabilities } }));

/** Where you are in a movie or episode. `keepalive` lets it finish as the page closes. */
export const reportProgress = async (id: string, positionMs: number, keepalive = false): Promise<UserData> =>
  unwrap(await api.POST("/items/{id}/progress", { params: { path: { id } }, body: { positionMs }, keepalive }));

/** Your unfinished movies and episodes, most recently watched first. */
export const resumeItems = async (limit = 24): Promise<ItemPage> =>
  unwrap(await api.GET("/items/resume", { params: { query: { limit } } }));

// Your own watch state and favorites. Each call returns the item's new data.
export const setPlayed = async (id: string, played: boolean): Promise<UserData> =>
  unwrap(
    played
      ? await api.PUT("/items/{id}/played", { params: { path: { id } } })
      : await api.DELETE("/items/{id}/played", { params: { path: { id } } }),
  );

export const setFavorite = async (id: string, favorite: boolean): Promise<UserData> =>
  unwrap(
    favorite
      ? await api.PUT("/items/{id}/favorite", { params: { path: { id } } })
      : await api.DELETE("/items/{id}/favorite", { params: { path: { id } } }),
  );

export const changePassword = async (currentPassword: string, newPassword: string): Promise<void> =>
  ensureOk(await api.PUT("/account/password", { body: { currentPassword, newPassword } }));

// Account administration (admin only).
export const listUsers = async (): Promise<Account[]> => unwrap(await api.GET("/users"));

export const createUser = async (body: NewAccount): Promise<Account> => unwrap(await api.POST("/users", { body }));

export const updateUser = async (id: string, body: AccountPatch): Promise<Account> =>
  unwrap(await api.PATCH("/users/{id}", { params: { path: { id } }, body }));

export const deleteUser = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/users/{id}", { params: { path: { id } } }));

export const resetPassword = async (id: string, pw: string): Promise<void> =>
  ensureOk(await api.PUT("/users/{id}/password", { params: { path: { id } }, body: { password: pw } }));
