// Package jellyfin adapts Jellyfin client requests onto Skein. It owns the
// Jellyfin wire format (PascalCase DTOs, case-insensitive paths) so that
// none of it leaks into the native core.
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
