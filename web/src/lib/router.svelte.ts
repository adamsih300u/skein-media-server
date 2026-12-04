// A tiny typed router over the History API. The app lives under /web/;
// the Go server returns index.html for every /web/* path.
const BASE = "/web";

export type Route =
  | { name: "home" }
  | { name: "library"; id: string }
  | { name: "item"; id: string }
  | { name: "search"; q: string }
  | { name: "admin" }
  | { name: "account" }
  | { name: "notFound" };

function parse(url: URL): Route {
  const path = url.pathname.startsWith(BASE) ? url.pathname.slice(BASE.length) : url.pathname;
  const parts = path.split("/").filter(Boolean);
  switch (parts[0]) {
    case undefined:
      return { name: "home" };
    case "library":
      return parts[1] ? { name: "library", id: parts[1] } : { name: "notFound" };
    case "item":
      return parts[1] ? { name: "item", id: parts[1] } : { name: "notFound" };
    case "search":
      return { name: "search", q: url.searchParams.get("q") ?? "" };
    case "admin":
      return { name: "admin" };
    case "account":
      return { name: "account" };
    default:
      return { name: "notFound" };
  }
}

class Router {
  route = $state<Route>(parse(new URL(location.href)));

  constructor() {
    addEventListener("popstate", () => (this.route = parse(new URL(location.href))));
    // Intercept plain clicks on in-app links so navigation never reloads.
    document.addEventListener("click", (e) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
        return;
      const a = (e.target as Element | null)?.closest("a");
      if (!a || a.target || !a.href.startsWith(location.origin + BASE)) return;
      e.preventDefault();
      this.go(a.href);
    });
  }

  go(href: string, replace = false): void {
    const url = new URL(href, location.origin);
    if (replace) history.replaceState(null, "", url);
    else history.pushState(null, "", url);
    this.route = parse(url);
    scrollTo(0, 0);
  }
}

export const router = new Router();

/** Build an in-app href. */
export const href = (path: string): string => BASE + path;
