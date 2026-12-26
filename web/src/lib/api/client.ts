// Typed client for the native API. Paths, params and bodies are checked
// against schema.gen.ts, which is generated from api/openapi/skein.yaml,
// so the client cannot drift from the server contract.
import createClient, { type Middleware } from "openapi-fetch";
import { WEB_VERSION } from "../version";
import { API_LEVEL } from "./level.gen";
import type { components, paths } from "./schema.gen";

type Schemas = components["schemas"];
export type SystemInfo = Schemas["SystemInfo"];
export type Role = Schemas["Role"];
export type User = Schemas["User"];
export type Session = Schemas["Session"];
export type CodeRequest = Schemas["CodeRequest"];
export type Library = Schemas["Library"];
export type LibraryKind = Schemas["LibraryKind"];
export type Appearance = Schemas["Appearance"];
export type AppearanceSettings = Schemas["AppearanceSettings"];
export type Palette = Schemas["Palette"];
export type Theme = Schemas["Theme"];
export type TileStyle = Schemas["TileStyle"];
export type Item = Schemas["Item"];
export type ItemKind = Schemas["ItemKind"];
export type ItemDetail = Schemas["ItemDetail"];
export type ItemEdit = Schemas["ItemEdit"];
export type ItemEditor = Schemas["ItemEditor"];
export type AdminTags = Schemas["AdminTags"];
export type FolderList = Schemas["FolderList"];
export type FolderListing = Schemas["FolderListing"];
export type MusicTagEdit = Schemas["MusicTagEdit"];
export type MusicTagState = Schemas["MusicTagState"];
export type ItemPage = Schemas["ItemPage"];
export type ItemFilters = Schemas["ItemFilters"];
export type Collection = Schemas["Collection"];
export type CollectionEdit = Schemas["CollectionEdit"];
export type TagCount = Schemas["TagCount"];
export type LetterEntry = Schemas["LetterEntry"];
export type ContinuePage = Schemas["ContinuePage"];
export type Extra = Schemas["Extra"];
export type ExtraKind = Schemas["ExtraKind"];
export type SortField = Schemas["SortField"];
export type NowPlayingReport = Schemas["NowPlayingReport"];
export type ActiveStream = Schemas["ActiveStream"];
export type ListItemsQuery = NonNullable<paths["/items"]["get"]["parameters"]["query"]>;
export type LetterIndexQuery = NonNullable<paths["/items/letters"]["get"]["parameters"]["query"]>;
export type ItemFiltersQuery = NonNullable<paths["/items/filters"]["get"]["parameters"]["query"]>;
export type LatestItemsQuery = NonNullable<paths["/items/latest"]["get"]["parameters"]["query"]>;
export type ImageKind = Schemas["ImageKind"];
export type ArtProvider = Schemas["ArtProvider"];
export type ArtStatus = Schemas["ArtStatus"];
export type ProviderStatus = Schemas["ProviderStatus"];
export type ItemMetadata = Schemas["ItemMetadata"];
export type Person = Schemas["Person"];
export type PersonDetail = Schemas["PersonDetail"];
export type MetadataSource = Schemas["MetadataSource"];
export type LibraryOptions = Schemas["LibraryOptions"];
export type LibraryOptionsPatch = Schemas["LibraryOptionsPatch"];
export type UserData = Schemas["UserData"];
export type Account = Schemas["Account"];
export type NewAccount = Schemas["NewAccount"];
export type HistoryGroup = Schemas["HistoryGroup"];
export type WatchHistory = Schemas["WatchHistory"];
export type WatchEntry = Schemas["WatchEntry"];
export type AccountPatch = Schemas["AccountPatch"];
export type TranscodeReport = Schemas["TranscodeReport"];
export type TranscodeSettings = Schemas["TranscodeSettings"];
export type ApiKey = Schemas["ApiKey"];
export type ApiKeyScope = Schemas["ApiKeyScope"];
export type CreatedApiKey = Schemas["CreatedApiKey"];
export type NetworkSettings = Schemas["NetworkSettings"];
export type NetworkSettingsView = Schemas["NetworkSettingsView"];
export type TranscodeSettingsView = Schemas["TranscodeSettingsView"];
export type ConvertProfile = Schemas["ConvertProfile"];
export type ConvertProfileInput = Schemas["ConvertProfileInput"];
export type ConvertAudio = Schemas["ConvertAudio"];
export type ConvertWindow = Schemas["ConvertWindow"];
export type ConvertJob = Schemas["ConvertJob"];
export type ConvertQueue = Schemas["ConvertQueue"];
export type ConvertGroup = Schemas["ConvertGroup"];
export type ConvertBulk = Schemas["ConvertBulk"];
export type ConvertQueueQuery = NonNullable<paths["/convert/queue"]["get"]["parameters"]["query"]>;
export type ConvertEvent = Schemas["ConvertEvent"];
export type WorkerList = Schemas["WorkerList"];
export type Worker = Schemas["Worker"];
export type WorkerSettings = Schemas["WorkerSettings"];
export type EncoderStatus = Schemas["EncoderStatus"];
export type PlaybackCaps = Schemas["PlaybackCaps"];
export type CodecProfile = Schemas["CodecProfile"];
export type CodecLimit = Schemas["CodecLimit"];
export type PlaybackPlan = Schemas["PlaybackPlan"];
export type PlaybackReason = Schemas["PlaybackReason"];
export type MediaStream = Schemas["MediaStream"];
export type Chapter = Schemas["Chapter"];
export type Markers = Schemas["Markers"];
export type MarkerJobs = Schemas["MarkerJobs"];
export type Trickplay = Schemas["Trickplay"];
export type TrickplayJobs = Schemas["TrickplayJobs"];
export type Bookmark = Schemas["Bookmark"];
export type BookInfo = Schemas["BookInfo"];
export type SeriesSummary = Schemas["SeriesSummary"];
export type MusicInfo = Schemas["MusicInfo"];
export type Playlist = Schemas["Playlist"];
export type PlaylistDetail = Schemas["PlaylistDetail"];
export type PlaylistUpdate = Schemas["PlaylistUpdate"];
export type Station = Schemas["Station"];
export type StationInput = Schemas["StationInput"];
export type SubsonicAccess = Schemas["SubsonicAccess"];
export type Podcast = Schemas["Podcast"];
export type PodcastEpisode = Schemas["PodcastEpisode"];
export type LiveChannel = Schemas["LiveChannel"];
export type LiveProgram = Schemas["LiveProgram"];
export type LiveGuide = Schemas["LiveGuide"];
export type LiveSession = Schemas["LiveSession"];
export type LiveFeed = Schemas["LiveFeed"];
export type LiveFeedKind = Schemas["LiveFeedKind"];
export type LiveFeedInput = Schemas["LiveFeedInput"];
export type LiveLineup = Schemas["LiveLineup"];
export type LiveChannelPatch = Schemas["LiveChannelPatch"];
export type LanguageFilter = Schemas["LanguageFilter"];
export type LanguageSettings = Schemas["LanguageSettings"];
export type LanguageCategory = Schemas["LanguageCategory"];
export type LanguageTitle = Schemas["LanguageTitle"];
export type LanguageTitleChange = Schemas["LanguageTitleChange"];
export type LanguageAnalysis = Schemas["LanguageAnalysis"];
export type LanguageMuteChange = Schemas["LanguageMuteChange"];
export type PartyInfo = Schemas["PartyInfo"];
export type PartyState = Schemas["PartyState"];
export type MixInfo = Schemas["MixInfo"];
export type MixDetail = Schemas["MixDetail"];
export type Wrapped = Schemas["Wrapped"];
export type WrappedEntry = Schemas["WrappedEntry"];
export type WrappedGenre = Schemas["WrappedGenre"];
export type WrappedInsight = Schemas["WrappedInsight"];

/** Thrown for any non-2xx response, with the server's message. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

let token: string | null = null;
let onUnauthorized: () => void = () => {};

/** Wire the session store in without a circular import. */
export function configureAuth(initialToken: string | null, unauthorized: () => void): void {
  token = initialToken;
  onUnauthorized = unauthorized;
}

export function setToken(t: string | null): void {
  token = t;
}

/** Headers for requests made outside the typed client (hls.js). */
export function authHeaders(): Record<string, string> {
  return token ? { Authorization: `Bearer ${token}` } : {};
}

/**
 * A media element can't send headers, so a stream URL carries the session
 * token as `api_key`. The server accepts that on the stream route only.
 */
export function withStreamToken(path: string): string {
  if (!token) return path;
  return `${path}${path.includes("?") ? "&" : "?"}api_key=${encodeURIComponent(token)}`;
}

const auth: Middleware = {
  onRequest({ request }) {
    // ADR 0062: the server refuses a level it no longer supports.
    request.headers.set("X-Skein-Client", `web/${WEB_VERSION}`);
    request.headers.set("X-Skein-Api-Level", String(API_LEVEL));
    if (token) request.headers.set("Authorization", `Bearer ${token}`);
    return request;
  },
  onResponse({ response }) {
    if (response.status === 401 && token) onUnauthorized();
    return response;
  },
};

export const api = createClient<paths>({
  baseUrl: "/api/v1",
  // The spec declares arrays as form + explode:false, i.e. kinds=movie,series.
  querySerializer: { array: { style: "form", explode: false } },
});
api.use(auth);

/** Unwrap an openapi-fetch result, throwing ApiError on failure. */
export function unwrap<T>(res: { data?: T; error?: unknown; response: Response }): T {
  if (res.data !== undefined) return res.data;
  const msg = (res.error as { message?: string } | undefined)?.message;
  throw new ApiError(res.response.status, msg ?? `HTTP ${res.response.status}`);
}

/** Unwrap a response with no body (204/202). */
export function ensureOk(res: { error?: unknown; response: Response }): void {
  if (res.response.ok) return;
  const msg = (res.error as { message?: string } | undefined)?.message;
  throw new ApiError(res.response.status, msg ?? `HTTP ${res.response.status}`);
}
export type Recipient = Schemas["Recipient"];
export type SentRecommendation = Schemas["SentRecommendation"];
export type RecommendTargets = Schemas["RecommendTargets"];
export type Recommendation = Schemas["Recommendation"];
export type Preferences = Schemas["Preferences"];
export type UserAppearance = Schemas["UserAppearance"];
export type CaptionStyle = Schemas["CaptionStyle"];
export type LibraryLayout = Schemas["LibraryLayout"];
export type LibraryChooser = Schemas["LibraryChooser"];
export type BudgetLimit = Schemas["BudgetLimit"];
export type BudgetStatus = Schemas["BudgetStatus"];
export type Backup = Schemas["Backup"];
export type BackupList = Schemas["BackupList"];
