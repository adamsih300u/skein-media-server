// Language filter API calls. Components import these, never raw paths.
import { api, ensureOk, unwrap, type LanguageAnalysis, type LanguageFilter, type LanguageMuteChange, type LanguageSettings, type LanguageTitleChange } from "./client";

export const getLanguageFilter = async (): Promise<LanguageFilter> => unwrap(await api.GET("/language-filter"));

export const saveLanguageSettings = async (body: LanguageSettings): Promise<LanguageSettings> =>
  unwrap(await api.PUT("/language-filter/settings", { body }));

/** `add` queues a movie or episode, or every episode of a season or series. */
export const changeLanguageTitle = async (id: string, action: LanguageTitleChange["action"]): Promise<number> =>
  unwrap(await api.POST("/language-filter/titles/{id}", { params: { path: { id } }, body: { action } })).queued;

export const removeLanguageTitle = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/language-filter/titles/{id}", { params: { path: { id } } }));

export const getLanguageMutes = async (id: string): Promise<LanguageAnalysis> =>
  unwrap(await api.GET("/language-filter/titles/{id}/mutes", { params: { path: { id } } }));

export const setLanguageMute = async (id: string, body: LanguageMuteChange): Promise<void> =>
  ensureOk(await api.PUT("/language-filter/titles/{id}/mutes", { params: { path: { id } }, body }));

/** Positive shows the subtitles later. The server moves every cue and line mute. */
export const setSubtitleDelay = async (id: string, delayMs: number): Promise<void> =>
  ensureOk(await api.PUT("/items/{id}/subtitle-delay", { params: { path: { id } }, body: { delayMs } }));
