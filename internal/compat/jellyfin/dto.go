// Package jellyfin adapts Jellyfin client requests onto Skein. It owns the
// Jellyfin wire format (PascalCase DTOs, case-insensitive paths and query
// keys, MediaBrowser auth headers) so that none of it leaks into the core.
package jellyfin

// PublicSystemInfo mirrors Jellyfin's PublicSystemInfo DTO, returned
// unauthenticated so clients can identify a server before login.
type PublicSystemInfo struct {
	LocalAddress           string `json:"LocalAddress"`
	ServerName             string `json:"ServerName"`
	Version                string `json:"Version"`
	ProductName            string `json:"ProductName"`
	OperatingSystem        string `json:"OperatingSystem"`
	ID                     string `json:"Id"`
	StartupWizardCompleted bool   `json:"StartupWizardCompleted"`
}

// SystemInfo is the authenticated superset of PublicSystemInfo.
type SystemInfo struct {
	PublicSystemInfo
	CanSelfRestart         bool `json:"CanSelfRestart"`
	HasPendingRestart      bool `json:"HasPendingRestart"`
	IsShuttingDown         bool `json:"IsShuttingDown"`
	SupportsLibraryMonitor bool `json:"SupportsLibraryMonitor"`
}

// BrandingOptions is GET /Branding/Configuration.
type BrandingOptions struct {
	LoginDisclaimer     string `json:"LoginDisclaimer"`
	CustomCSS           string `json:"CustomCss"`
	SplashscreenEnabled bool   `json:"SplashscreenEnabled"`
}

// DisplayPreferences is the minimum clients need from GET /DisplayPreferences/{id}.
type DisplayPreferences struct {
	ID                 string            `json:"Id"`
	SortBy             string            `json:"SortBy"`
	SortOrder          string            `json:"SortOrder"`
	RememberIndexing   bool              `json:"RememberIndexing"`
	RememberSorting    bool              `json:"RememberSorting"`
	ScrollDirection    string            `json:"ScrollDirection"`
	ShowBackdrop       bool              `json:"ShowBackdrop"`
	ShowSidebar        bool              `json:"ShowSidebar"`
	Client             string            `json:"Client"`
	CustomPrefs        map[string]string `json:"CustomPrefs"`
	PrimaryImageHeight int               `json:"PrimaryImageHeight"`
	PrimaryImageWidth  int               `json:"PrimaryImageWidth"`
}
