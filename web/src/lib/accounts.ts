// Accounts this browser has signed in to, so "Switch user" needs no password.
// Pure list helpers; the session store owns persistence.
import type { Session } from "./api/client";

/** Puts a session first, replacing any older one for the same user. */
export const remember = (list: readonly Session[], s: Session): Session[] => [
  s,
  ...list.filter((x) => x.user.id !== s.user.id),
];

export const forget = (list: readonly Session[], userId: string): Session[] =>
  list.filter((x) => x.user.id !== userId);

export const othersThan = (list: readonly Session[], userId: string | undefined): Session[] =>
  list.filter((x) => x.user.id !== userId);

/** Reads a saved list, ignoring anything that is not one. */
export function parseSaved(raw: string | null): Session[] {
  try {
    const v: unknown = raw ? JSON.parse(raw) : [];
    return Array.isArray(v) ? (v as Session[]).filter((s) => typeof s?.token === "string" && typeof s.user?.id === "string") : [];
  } catch {
    return [];
  }
}
