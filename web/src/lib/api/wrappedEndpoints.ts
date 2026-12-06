// Wrapped API call. Components import this, never raw paths.
import { api, unwrap, type Wrapped } from "./client";

/** The caller's plays for a year (default: this year), with days cut in their own time zone. */
export const getWrapped = async (year?: number): Promise<Wrapped> =>
  unwrap(
    await api.GET("/me/wrapped", {
      params: { query: { ...(year === undefined ? {} : { year }), tz: Intl.DateTimeFormat().resolvedOptions().timeZone } },
    }),
  );
