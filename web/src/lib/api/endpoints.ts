// One function per API call the UI makes. Components import these, never
// raw paths, so a contract change surfaces as a type error in one file.
import { spentMessage } from "../budget";
import {
  api,
  ApiError,
  ensureOk,
  type BudgetLimit,
  type ConvertBulk,
  type ConvertQueueQuery,
  type WorkerList,
  type BudgetStatus,
  unwrap,
  type Appearance,
  type AppearanceSettings,
  type Extra,
  type Item,
  type ItemDetail,
  type ContinuePage,
  type ItemPage,
  type PersonDetail,
  type Library,
  type LibraryKind,
  type LibraryOptions,
  type LibraryOptionsPatch,
  type LatestItemsQuery,
  type ListItemsQuery,
  type ItemFilters,
  type ItemFiltersQuery,
  type LetterEntry,
  type LetterIndexQuery,
  type Account,
  type Bookmark,
  type Chapter,
  type MarkerJobs,
  type Trickplay,
  type TrickplayJobs,
  type Markers,
  type AccountPatch,
  type NewAccount,
  type PlaybackCaps,
  type PlaybackPlan,
  type Preferences,
  type UserAppearance,
  type Recommendation,
  type SeriesSummary,
  type RecommendTargets,
  type Session,
  type TranscodeReport,
  type WorkerSettings,
  type TranscodeSettings,
  type TranscodeSettingsView,
  type ConvertProfile,
  type ConvertProfileInput,
  type ConvertEvent,
  type ConvertQueue,
  type NetworkSettings,
  type NetworkSettingsView,
  type UserData,
  type SystemInfo,
  type User,
} from "./client";
import { deviceId, deviceName } from "../device";

export const getSystemInfo = async (): Promise<SystemInfo> => unwrap(await api.GET("/system/info"));

export const getTranscodeReport = async (): Promise<TranscodeReport> =>
  unwrap(await api.GET("/transcode"));

export const getTranscodeSettings = async (): Promise<TranscodeSettingsView> =>
  unwrap(await api.GET("/transcode/settings"));

export const setTranscodeSettings = async (body: TranscodeSettings): Promise<TranscodeSettingsView> =>
  unwrap(await api.PUT("/transcode/settings", { body }));

export const listWorkers = async (): Promise<WorkerList> => unwrap(await api.GET("/workers"));

export const setWorkerSettings = async (id: string, body: WorkerSettings): Promise<WorkerSettings> =>
  unwrap(await api.PUT("/workers/{workerId}", { params: { path: { workerId: id } }, body }));

export const forgetWorker = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/workers/{workerId}", { params: { path: { workerId: id } } }));

export const getNetworkSettings = async (): Promise<NetworkSettingsView> =>
  unwrap(await api.GET("/network/settings"));

export const setNetworkSettings = async (body: NetworkSettings): Promise<NetworkSettingsView> =>
  unwrap(await api.PUT("/network/settings", { body }));

/** The theme and tile style. Public, so the sign-in page can wear it. */
export const getAppearance = async (): Promise<Appearance> => unwrap(await api.GET("/appearance"));

export const setAppearance = async (body: AppearanceSettings): Promise<Appearance> =>
  unwrap(await api.PUT("/appearance", { body }));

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

// manage: an admin's screens need every library, whatever their own view limits are.
export const listLibraries = async (manage = false): Promise<Library[]> =>
  unwrap(await api.GET("/libraries", { params: { query: manage ? { manage } : {} } }));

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

/** Where each first letter starts in the list that listItems gives with sort=name. */
export const itemLetters = async (query: LetterIndexQuery): Promise<LetterEntry[]> =>
  (await unwrap(await api.GET("/items/letters", { params: { query } }))).letters;

/** The genres and collections that can narrow a list. */
export const listFilters = async (query: ItemFiltersQuery): Promise<ItemFilters> =>
  unwrap(await api.GET("/items/filters", { params: { query } }));

/** Recently added, with several new episodes of a show folded into one tile. */
export const latestItems = async (query: LatestItemsQuery = {}): Promise<ItemPage> =>
  unwrap(await api.GET("/items/latest", { params: { query } }));

export const getItem = async (id: string): Promise<ItemDetail> =>
  unwrap(await api.GET("/items/{id}", { params: { path: { id } } }));

/** A credited person. 404 when none of their titles are visible to you. */
export const getPerson = async (id: string): Promise<PersonDetail> =>
  unwrap(await api.GET("/people/{id}", { params: { path: { id } } }));

/** A movie's trailers and other bonus videos, trailers first. */
export const listItemExtras = async (id: string): Promise<Extra[]> =>
  unwrap(await api.GET("/items/{id}/extras", { params: { path: { id } } }));

/**
 * How to play an item or extra here: direct, or why not. `audioIndex` picks
 * another audio track. `languageFilter` turns the filter on or off for this
 * playback; leave it out to follow the account setting.
 */
export async function planPlayback(id: string, capabilities: PlaybackCaps, audioIndex?: number, languageFilter?: boolean): Promise<PlaybackPlan> {
  const res = await api.POST("/items/{id}/playback", {
    params: { path: { id } },
    body: {
      capabilities,
      ...(audioIndex === undefined ? {} : { audioIndex }),
      ...(languageFilter === undefined ? {} : { languageFilter }),
    },
  });
  if (res.response.status === 403) throw new ApiError(403, spentMessage(res.error as unknown as BudgetStatus)); // viewing budget used up
  return unwrap(res);
}

/** One text subtitle track, as WebVTT. */
export const getSubtitle = async (id: string, index: number): Promise<string> =>
  unwrap(await api.GET("/items/{id}/subtitles/{index}", { params: { path: { id, index } }, parseAs: "text" })) as string;

/** The file's chapter marks, in order; empty when it has none. */
export const listChapters = async (id: string): Promise<Chapter[]> =>
  unwrap(await api.GET("/items/{id}/chapters", { params: { path: { id } } }));

/** Where the intro and the credits are; a span is missing when none was found. */
export const getMarkers = async (id: string): Promise<Markers> =>
  unwrap(await api.GET("/items/{id}/markers", { params: { path: { id } } }));

/** The episode that plays after this one; undefined after the last. */
export async function getFollowingEpisode(id: string): Promise<Item | undefined> {
  const page = unwrap(await api.GET("/items/{id}/next", { params: { path: { id } } }));
  return page.items[0];
}

/** The layout of a title's scrub-bar preview sheets; rejects when it has none. */
export const getTrickplay = async (id: string): Promise<Trickplay> =>
  unwrap(await api.GET("/items/{id}/trickplay", { params: { path: { id } } }));

/** One preview sheet, a JPEG. */
export const getTrickplaySheet = async (id: string, sheet: number): Promise<Blob> =>
  unwrap(await api.GET("/items/{id}/trickplay/{sheet}", { params: { path: { id, sheet } }, parseAs: "blob" }));

/** The trickplay queue and the space the sheets use (admin). */
export const getTrickplayJobs = async (): Promise<TrickplayJobs> => unwrap(await api.GET("/trickplay-jobs"));

/** The marker queue and the machine that runs each title (admin). */
export const getMarkerJobs = async (): Promise<MarkerJobs> => unwrap(await api.GET("/marker-jobs"));

/** Where you are in a movie or episode. `keepalive` lets it finish as the page closes. */
export const reportProgress = async (id: string, positionMs: number, keepalive = false): Promise<UserData> =>
  unwrap(await api.POST("/items/{id}/progress", { params: { path: { id } }, body: { positionMs }, keepalive }));

/** Your bookmarks in a book, in book order. */
export const listBookmarks = async (id: string): Promise<Bookmark[]> =>
  unwrap(await api.GET("/items/{id}/bookmarks", { params: { path: { id } } }));

export const addBookmark = async (id: string, positionMs: number, title: string): Promise<Bookmark> =>
  unwrap(await api.POST("/items/{id}/bookmarks", { params: { path: { id } }, body: { positionMs, title } }));

export const removeBookmark = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/bookmarks/{id}", { params: { path: { id } } }));


/** Unfinished titles and the next episode of each show, as the server ranks them. */
export const continueItems = async (limit = 24): Promise<ContinuePage> =>
  unwrap(await api.GET("/items/continue", { params: { query: { limit } } }));

/** Sets a movie, or the show an episode belongs to, aside until you watch it again. */
export const dismissContinue = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/items/{id}/continue/dismiss", { params: { path: { id } } }));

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

/** What is left of the caller's viewing allowance. */
export const getBudget = async (): Promise<BudgetStatus> => unwrap(await api.GET("/account/budget"));

/** Limit an account's viewing time (admin). */
export const setBudget = async (id: string, body: BudgetLimit): Promise<BudgetLimit> =>
  unwrap(await api.PUT("/users/{id}/budget", { params: { path: { id } }, body }));

export const clearBudget = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/users/{id}/budget", { params: { path: { id } } }));

export const getUserAppearance = async (): Promise<UserAppearance> => unwrap(await api.GET("/account/appearance"));

export const setUserAppearance = async (body: UserAppearance): Promise<UserAppearance> =>
  unwrap(await api.PUT("/account/appearance", { body }));

/** Keeps captions on or off for every title (ADR 0041). */
export const setCaptionsPreference = async (on: boolean): Promise<void> =>
  ensureOk(await api.PUT("/account/captions", { body: { on } }));

export const getPreferences = async (): Promise<Preferences> => unwrap(await api.GET("/account/preferences"));

export const setPreferences = async (body: Preferences): Promise<Preferences> =>
  unwrap(await api.PUT("/account/preferences", { body }));

// Recommending an item to another user.
export const getRecommendTargets = async (id: string): Promise<RecommendTargets> =>
  unwrap(await api.GET("/items/{id}/recommendations", { params: { path: { id } } }));

export const recommendItem = async (id: string, toUser: string, note: string): Promise<void> =>
  ensureOk(await api.POST("/items/{id}/recommendations", { params: { path: { id } }, body: { toUser, note } }));

export const listRecommendations = async (): Promise<Recommendation[]> =>
  unwrap(await api.GET("/recommendations", { params: { query: { limit: 24 } } })).items;

export const endRecommendation = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/recommendations/{id}", { params: { path: { id } } }));

// Account administration (admin only).
export const listUsers = async (): Promise<Account[]> => unwrap(await api.GET("/users"));

export const createUser = async (body: NewAccount): Promise<Account> => unwrap(await api.POST("/users", { body }));

export const updateUser = async (id: string, body: AccountPatch): Promise<Account> =>
  unwrap(await api.PATCH("/users/{id}", { params: { path: { id } }, body }));

export const deleteUser = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/users/{id}", { params: { path: { id } } }));

export const resetPassword = async (id: string, pw: string): Promise<void> =>
  ensureOk(await api.PUT("/users/{id}/password", { params: { path: { id } }, body: { password: pw } }));

/** Rereads every .nfo file and refetches provider text, e.g. after editing NFOs. */
export const rescanLibraryMetadata = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/libraries/{id}/rescan-metadata", { params: { path: { id } } }));

/** An audiobook library's series, each with the books you can see in it. */
export const listBookSeries = async (libraryId: string): Promise<SeriesSummary[]> =>
  unwrap(await api.GET("/libraries/{id}/series", { params: { path: { id: libraryId } } }));

export const getBookSeries = async (id: string): Promise<SeriesSummary> =>
  unwrap(await api.GET("/series/{id}", { params: { path: { id } } }));

/** Library conversion (admin): profiles, and the queue of files they rewrite on disk. */
export const listConvertProfiles = async (): Promise<ConvertProfile[]> => unwrap(await api.GET("/convert/profiles"));

export const createConvertProfile = async (body: ConvertProfileInput): Promise<ConvertProfile> =>
  unwrap(await api.POST("/convert/profiles", { body }));

export const updateConvertProfile = async (id: string, body: ConvertProfileInput): Promise<ConvertProfile> =>
  unwrap(await api.PUT("/convert/profiles/{id}", { params: { path: { id } }, body }));

export const deleteConvertProfile = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/convert/profiles/{id}", { params: { path: { id } } }));

/** One view of the queue (ADR 0084). Pass group or error to list one group's jobs. */
export const getConvertQueue = async (query: ConvertQueueQuery = {}): Promise<ConvertQueue> =>
  unwrap(await api.GET("/convert/queue", { params: { query } }));

/** Retry or remove every job in a view or group. Returns how many it changed. */
export const bulkConvertQueue = async (body: ConvertBulk): Promise<number> =>
  unwrap(await api.POST("/convert/bulk", { body })).affected;

/** Queue movies, seasons or shows under a profile. Returns how many files were added. */
export const queueConversion = async (profileId: string, itemIds: string[]): Promise<{ queued: number; skipped: number }> =>
  unwrap(await api.POST("/convert/queue", { body: { profileId, itemIds } }));

/** Stop or resume new conversion jobs. A running job finishes. */
export const setConvertPaused = async (paused: boolean): Promise<void> => {
  unwrap(await api.PUT("/convert/pause", { body: { paused } }));
};

export const clearConvertQueue = async (): Promise<void> => ensureOk(await api.DELETE("/convert/queue"));

export const removeConvertJob = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/convert/queue/{id}", { params: { path: { id } } }));

export const retryConvertJob = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/convert/queue/{id}/retry", { params: { path: { id } } }));

/** Move a waiting job ahead of every other waiting job (ADR 0087). */
export const topConvertJob = async (id: string): Promise<void> =>
  ensureOk(await api.POST("/convert/queue/{id}/top", { params: { path: { id } } }));

/** The log of one conversion job, oldest line first. */
export const getConvertJobEvents = async (id: string): Promise<ConvertEvent[]> =>
  unwrap(await api.GET("/convert/queue/{id}/events", { params: { path: { id } } })).events;
