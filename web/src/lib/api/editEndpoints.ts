// Admin item editing: details and the tags that drive per-user visibility.
import { api, unwrap, type ItemEdit, type ItemEditor } from "./client";

export const getItemEdit = async (id: string): Promise<ItemEditor> =>
  unwrap(await api.GET("/items/{id}/edit", { params: { path: { id } } }));

export const setItemEdit = async (id: string, body: ItemEdit): Promise<ItemEditor> =>
  unwrap(await api.PUT("/items/{id}/edit", { params: { path: { id } }, body }));

export const getAdminTags = async (id: string): Promise<string[]> =>
  unwrap(await api.GET("/items/{id}/admin-tags", { params: { path: { id } } })).tags;

export const setAdminTags = async (id: string, tags: string[]): Promise<string[]> =>
  unwrap(await api.PUT("/items/{id}/admin-tags", { params: { path: { id } }, body: { tags } })).tags;
