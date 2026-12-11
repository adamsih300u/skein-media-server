// Backup calls (ADR 0060). Upload and download go around the typed client:
// they carry a file, not JSON.
import { api, ApiError, authHeaders, ensureOk, unwrap, type Backup, type BackupList } from "./client";

const path = (name: string): string => `/api/v1/backups/${encodeURIComponent(name)}`;

export const getBackups = async (): Promise<BackupList> => unwrap(await api.GET("/backups"));

export const createBackup = async (): Promise<Backup> => unwrap(await api.POST("/backups"));

export const saveBackupKeep = async (keep: number): Promise<BackupList> =>
  unwrap(await api.PUT("/backups/settings", { body: { keep } }));

export const deleteBackup = async (name: string): Promise<void> =>
  ensureOk(await api.DELETE("/backups/{name}", { params: { path: { name } } }));

/** Stages the restore. The server restarts a moment later. */
export const restoreBackup = async (name: string, confirm: string): Promise<void> =>
  void unwrap(await api.POST("/backups/{name}/restore", { params: { path: { name } }, body: { confirm } }));

async function failure(res: Response): Promise<ApiError> {
  const body = (await res.json().catch(() => ({}))) as { message?: string };
  return new ApiError(res.status, body.message ?? `HTTP ${res.status}`);
}

/** Sends the file as the request body, so the browser reads it from disk as it sends. */
export async function uploadBackup(file: File): Promise<Backup> {
  const res = await fetch(`/api/v1/backups/upload?name=${encodeURIComponent(file.name)}`, {
    method: "POST",
    headers: { ...authHeaders(), "Content-Type": "application/octet-stream" },
    body: file,
  });
  if (!res.ok) throw await failure(res);
  return (await res.json()) as Backup;
}

/** Fetches the archive with the session token and saves it through a link. */
export async function downloadBackup(name: string): Promise<void> {
  const res = await fetch(path(name), { headers: authHeaders() });
  if (!res.ok) throw await failure(res);
  const url = URL.createObjectURL(await res.blob());
  const a = Object.assign(document.createElement("a"), { href: url, download: name });
  a.click();
  URL.revokeObjectURL(url);
}
