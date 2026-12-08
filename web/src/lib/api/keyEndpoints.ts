import { api, ensureOk, unwrap, type ApiKey, type ApiKeyScope, type CreatedApiKey, type ScanSettings } from "./client";

export const listApiKeys = async (): Promise<ApiKey[]> => unwrap(await api.GET("/account/keys"));

export const createApiKey = async (name: string, scope: ApiKeyScope): Promise<CreatedApiKey> =>
  unwrap(await api.POST("/account/keys", { body: { name, scope } }));

export const getApiKeySecret = async (id: string): Promise<string> =>
  unwrap(await api.GET("/account/keys/{id}/secret", { params: { path: { id } } })).key;

export const deleteApiKey = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/account/keys/{id}", { params: { path: { id } } }));

export const getScanSettings = async (): Promise<ScanSettings> => unwrap(await api.GET("/scan/settings"));

export const setScanSettings = async (body: ScanSettings): Promise<ScanSettings> =>
  unwrap(await api.PUT("/scan/settings", { body }));
