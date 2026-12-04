// The signed-in session, persisted in localStorage and shared as runes state.
import { configureAuth, setToken, type Session, type User } from "./api/client";
import { home } from "./home.svelte";

const KEY = "skein.session";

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

  get user(): User | null {
    return this.current?.user ?? null;
  }

  signIn(s: Session): void {
    this.current = s;
    setToken(s.token);
    localStorage.setItem(KEY, JSON.stringify(s));
  }

  signOut(): void {
    this.current = null;
    home.clear();
    setToken(null);
    localStorage.removeItem(KEY);
  }
}

export const session = new SessionStore();
configureAuth(session.current?.token ?? null, () => session.signOut());
