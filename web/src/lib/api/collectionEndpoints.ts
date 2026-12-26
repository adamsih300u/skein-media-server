// Collections (ADR 0094): what everyone sees, and the admin's list.
import { api, ensureOk, unwrap, type Collection, type CollectionEdit, type TagCount } from "./client";

/** Collections with titles you can see. An admin passes manage for all, with their tags. */
export const listCollections = async (manage = false): Promise<Collection[]> =>
  unwrap(await api.GET("/collections", { params: { query: manage ? { manage } : {} } }));

export const listCollectionTags = async (): Promise<TagCount[]> => unwrap(await api.GET("/collections/tags"));

export const createCollection = async (body: CollectionEdit): Promise<Collection> =>
  unwrap(await api.POST("/collections", { body }));

export const updateCollection = async (id: string, body: CollectionEdit): Promise<Collection> =>
  unwrap(await api.PUT("/collections/{id}", { params: { path: { id } }, body }));

export const deleteCollection = async (id: string): Promise<void> =>
  ensureOk(await api.DELETE("/collections/{id}", { params: { path: { id } } }));
