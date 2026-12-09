// The signed-in session, persisted in localStorage and shared as runes state.
// Earlier sign-ins on this browser are kept too, so "Switch user" is one tap.
import { forget, othersThan, parseSaved, remember } from "./accounts";
import { configureAuth, setToken, type Session, type User } from "./api/client";
import { userLook } from "./userLook.svelte";
import { home } from "./home.svelte";

const KEY = "skein.session";
const SAVED = "skein.accounts";

function load(): Session | null {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? (JSON.parse(raw) as Session) : null;
  } catch {
    return null;
  }
}

class SessionStore {
  current = $state<Session | null>(load());
  saved = $state<Session[]>(parseSaved(localStorage.getItem(SAVED)));

  get user(): User | null {
    return this.current?.user ?? null;
  }

  /** Other accounts signed in on this browser. */
  get others(): Session[] {
    return othersThan(this.saved, this.user?.id);
  }

  signIn(s: Session): void {
    this.current = s;
    this.saved = remember(this.saved, s);
    setToken(s.token);
    localStorage.setItem(KEY, JSON.stringify(s));
    this.persist();
  }

  /** Ends this session for good: the token is dead, so it is forgotten. */
  signOut(): void {
    if (this.user) this.saved = forget(this.saved, this.user.id);
    this.park();
    this.persist();
  }

  /** Leaves the sign-in screen showing but keeps this account for switching back. */
  park(): void {
    this.current = null;
    home.clear();
    userLook.clear();
    setToken(null);
    localStorage.removeItem(KEY);
  }

  /** Becomes another saved account. Reloads so nothing of the last user stays in memory. */
  switchTo(userId: string): void {
    const target = this.saved.find((s) => s.user.id === userId);
    if (!target) return;
    localStorage.setItem(KEY, JSON.stringify(target));
    this.saved = remember(this.saved, target);
    this.persist();
    location.assign("/web/");
  }

  private persist(): void {
    localStorage.setItem(SAVED, JSON.stringify(this.saved));
  }
}

export const session = new SessionStore();
configureAuth(session.current?.token ?? null, () => session.signOut());
