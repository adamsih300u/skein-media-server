package jellyfin

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// Endpoints clients call on start-up whose features Skein doesn't have yet.
// Answering them correctly (rather than 404) keeps clients on the happy path.

func branding(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, BrandingOptions{})
}

func emptyCSS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	w.WriteHeader(http.StatusOK)
}

func falseJSON(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, false)
}

func noContent(w http.ResponseWriter, _ *http.Request, _ auth.Principal) {
	w.WriteHeader(http.StatusNoContent)
}

func emptyResult(w http.ResponseWriter, _ *http.Request, _ auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: []BaseItemDto{}})
}

func displayPreferences(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, DisplayPreferences{
		ID: r.PathValue("id"), SortBy: "SortName", SortOrder: "Ascending",
		RememberIndexing: false, RememberSorting: false, ScrollDirection: "Horizontal",
		ShowBackdrop: true, Client: readParams(r).str("client"), CustomPrefs: map[string]string{},
	})
}
