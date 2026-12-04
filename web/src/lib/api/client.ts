// Typed client for the native API. Paths, params and bodies are checked
// against schema.gen.ts, which is generated from api/openapi/skein.yaml,
// so the client cannot drift from the server contract.
import createClient from "openapi-fetch";
import type { components, paths } from "./schema.gen";

export const api = createClient<paths>({ baseUrl: "/api/v1" });

export type SystemInfo = components["schemas"]["SystemInfo"];
export type Role = components["schemas"]["Role"];

/** Fetch server identity; throws with a readable message on failure. */
export async function getSystemInfo(): Promise<SystemInfo> {
  const res = await api.GET("/system/info");
  if (res.data === undefined) {
    throw new Error(`system info failed: HTTP ${res.response.status}`);
  }
  return res.data;
}
