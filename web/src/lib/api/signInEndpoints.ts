// Approving the code a TV or other keyboard-less device is showing (ADR 0019).
import { api, ensureOk, unwrap, type CodeRequest } from "./client";

export const getCodeRequest = async (code: string): Promise<CodeRequest> =>
  unwrap(await api.GET("/auth/code/{code}", { params: { path: { code } } }));

export const approveCode = async (code: string): Promise<void> =>
  ensureOk(await api.POST("/auth/code/{code}/approve", { params: { path: { code } } }));
