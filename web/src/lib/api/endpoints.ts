// One function per API call the UI makes. Components import these, never
// raw paths, so a contract change surfaces as a type error in one file.
import {
  api,
  ensureOk,
  unwrap,
  type ItemDetail,
  type ItemPage,
  type Library,
  type LibraryKind,
  type ListItemsQuery,
  type Session,
  type SystemInfo,
  type User,
} from "./client";
import { deviceId, deviceName } from "../device";

export const getSystemInfo = async (): Promise<SystemInfo> => unwrap(await api.GET("/system/info"));

export const getSetupState = async (): Promise<boolean> =>
  unwrap(await api.GET("/setup")).needsSetup;

export const completeSetup = async (username: string, password: string): Promise<Session> =>
  unwrap(
    await api.POST("/setup", {
      body: { username, password, deviceId: deviceId(), deviceName: deviceName() },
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

export const listItems = async (query: ListItemsQuery): Promise<ItemPage> =>
  unwrap(await api.GET("/items", { params: { query } }));

export const getItem = async (id: string): Promise<ItemDetail> =>
  unwrap(await api.GET("/items/{id}", { params: { path: { id } } }));
