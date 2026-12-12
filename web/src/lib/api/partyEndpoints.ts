// Watch-together API calls. The event stream and commands live in
// party/session.svelte.ts, because the stream is read over fetch.
import { api, ensureOk, unwrap, type PartyInfo } from "./client";

/** Opens a room for something you can play. */
export const createParty = async (itemId: string): Promise<PartyInfo> =>
  unwrap(await api.POST("/parties", { body: { itemId } }));

/** A room, if the item it plays is visible to you. Throws ApiError 404 otherwise. */
export const getParty = async (id: string): Promise<PartyInfo> =>
  unwrap(await api.GET("/parties/{id}", { params: { path: { id } } }));

/** Invites another user to a room. Pick them from getRecommendTargets. */
export const inviteToParty = async (id: string, toUser: string): Promise<void> =>
  ensureOk(await api.POST("/parties/{id}/invitations", { params: { path: { id } }, body: { toUser } }));
