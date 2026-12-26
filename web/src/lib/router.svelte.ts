// A tiny typed router over the History API. The app lives under /web/;
// the Go server returns index.html for every /web/* path.
import { readFilter, type TitleFilter } from "./titleFilter";

const BASE = "/web";

export const adminTabs = ["playing", "libraries", "users", "language", "livetv", "keys", "appearance", "transcode", "workers", "network", "server"] as const;
export type AdminTab = (typeof adminTabs)[number];

export const accountTabs = ["account", "login", "playback", "home", "appearance", "about"] as const;
export type AccountTab = (typeof accountTabs)[number];

const asAccountTab = (s: string | undefined): AccountTab => accountTabs.find((t) => t === s) ?? "account";

const asTab = (s: string | undefined): AdminTab =>
  adminTabs.find((t) => t === s) ?? "libraries";

export type Route =
  | { name: "home" }
  | { name: "library"; id: string; folder: string; filter: TitleFilter }
  | { name: "collection"; id: string; filter: TitleFilter }
  | { name: "item"; id: string }
  | { name: "series"; id: string }
  | { name: "person"; id: string }
  | { name: "podcasts" }
  | { name: "live" }
  | { name: "wrapped" }
  | { name: "wrappedDetails" }
  | { name: "party"; id: string }
  | { name: "podcast"; id: string }
  | { name: "search"; q: string }
  | { name: "admin"; tab: AdminTab; user?: string | undefined }
  | { name: "account"; tab: AccountTab }
  | { name: "link"; code: string }
  | { name: "notFound" };

function parse(url: URL): Route {
  const path = url.pathname.startsWith(BASE) ? url.pathname.slice(BASE.length) : url.pathname;
  const parts = path.split("/").filter(Boolean);
  switch (parts[0]) {
    case undefined:
      return { name: "home" };
    case "library":
      return parts[1]
        ? { name: "library", id: parts[1], folder: url.searchParams.get("folder") ?? "", filter: readFilter(url.searchParams) }
        : { name: "notFound" };
    case "collection":
      return parts[1] ? { name: "collection", id: parts[1], filter: readFilter(url.searchParams) } : { name: "notFound" };
    case "item":
      return parts[1] ? { name: "item", id: parts[1] } : { name: "notFound" };
    case "series":
      return parts[1] ? { name: "series", id: parts[1] } : { name: "notFound" };
    case "person":
      return parts[1] ? { name: "person", id: parts[1] } : { name: "notFound" };
    case "podcasts":
      return { name: "podcasts" };
    case "live":
      return { name: "live" };
    case "wrapped":
      return { name: parts[1] === "details" ? "wrappedDetails" : "wrapped" };
    case "party":
      return parts[1] ? { name: "party", id: parts[1] } : { name: "notFound" };
    case "podcast":
      return parts[1] ? { name: "podcast", id: parts[1] } : { name: "notFound" };
    case "search":
      return { name: "search", q: url.searchParams.get("q") ?? "" };
    case "admin":
      return { name: "admin", tab: asTab(parts[1]), user: parts[1] === "users" ? parts[2] : undefined };
    case "account":
      return { name: "account", tab: asAccountTab(parts[1]) };
    case "link":
      return { name: "link", code: url.searchParams.get("code") ?? "" };
    default:
      return { name: "notFound" };
  }
}

/** Position in this tab's in-app history; 0 means nothing to go back to. */
const depth = (): number => (history.state as { depth?: number } | null)?.depth ?? 0;

class Router {
  route = $state<Route>(parse(new URL(location.href)));
  /** True when Back can return to an earlier in-app view. */
  canGoBack = $state(depth() > 0);

  constructor() {
    addEventListener("popstate", () => {
      this.route = parse(new URL(location.href));
      this.canGoBack = depth() > 0;
    });
    // Intercept plain clicks on in-app links so navigation never reloads.
    document.addEventListener("click", (e) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
        return;
      const a = (e.target as Element | null)?.closest("a");
      if (!a || a.target || !a.href.startsWith(location.origin + BASE)) return;
      e.preventDefault();
      // Links marked data-replace (tab bars) switch views without adding a Back stop.
      this.go(a.href, "replace" in a.dataset);
    });
  }

  go(href: string, replace = false): void {
    const url = new URL(href, location.origin);
    if (replace) history.replaceState({ depth: depth() }, "", url);
    else history.pushState({ depth: depth() + 1 }, "", url);
    this.route = parse(url);
    this.canGoBack = depth() > 0;
    scrollTo(0, 0);
  }

  /** Return to the previous in-app view, or home when this is the entry page. */
  back(): void {
    if (this.canGoBack) history.back();
    else this.go(BASE + "/", true);
  }
}

export const router = new Router();

/** Build an in-app href. */
export const href = (path: string): string => BASE + path;
