import { api, ensureOk, unwrap } from "./client";

/** The profile a show converts new episodes under, or null when auto-queue is off. */
export async function getConvertAuto(seriesId: string): Promise<string | null> {
  const res = await api.GET("/convert/auto/{seriesId}", { params: { path: { seriesId } } });
  if (res.response.status === 404) return null;
  return unwrap(res).profileId;
}

export const setConvertAuto = async (seriesId: string, profileId: string): Promise<void> => {
  unwrap(await api.PUT("/convert/auto/{seriesId}", { params: { path: { seriesId } }, body: { profileId } }));
};

export const clearConvertAuto = async (seriesId: string): Promise<void> =>
  ensureOk(await api.DELETE("/convert/auto/{seriesId}", { params: { path: { seriesId } } }));
