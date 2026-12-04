package jellyfin

// UserDto mirrors the parts of Jellyfin's UserDto that clients read.
type UserDto struct {
	Name                      string            `json:"Name"`
	ServerID                  string            `json:"ServerId"`
	ID                        string            `json:"Id"`
	HasPassword               bool              `json:"HasPassword"`
	HasConfiguredPassword     bool              `json:"HasConfiguredPassword"`
	HasConfiguredEasyPassword bool              `json:"HasConfiguredEasyPassword"`
	EnableAutoLogin           bool              `json:"EnableAutoLogin"`
	Policy                    UserPolicy        `json:"Policy"`
	Configuration             UserConfiguration `json:"Configuration"`
}

// UserPolicy is the subset of Jellyfin's policy clients gate features on.
type UserPolicy struct {
	IsAdministrator                 bool     `json:"IsAdministrator"`
	IsHidden                        bool     `json:"IsHidden"`
	IsDisabled                      bool     `json:"IsDisabled"`
	EnableAllFolders                bool     `json:"EnableAllFolders"`
	EnabledFolders                  []string `json:"EnabledFolders"`
	EnableMediaPlayback             bool     `json:"EnableMediaPlayback"`
	EnableAudioPlaybackTranscoding  bool     `json:"EnableAudioPlaybackTranscoding"`
	EnableVideoPlaybackTranscoding  bool     `json:"EnableVideoPlaybackTranscoding"`
	EnablePlaybackRemuxing          bool     `json:"EnablePlaybackRemuxing"`
	EnableContentDownloading        bool     `json:"EnableContentDownloading"`
	EnableRemoteAccess              bool     `json:"EnableRemoteAccess"`
	SyncPlayAccess                  string   `json:"SyncPlayAccess"`
	AuthenticationProviderID        string   `json:"AuthenticationProviderId"`
	PasswordResetProviderID         string   `json:"PasswordResetProviderId"`
	EnableUserPreferenceAccess      bool     `json:"EnableUserPreferenceAccess"`
	EnableRemoteControlOfOtherUsers bool     `json:"EnableRemoteControlOfOtherUsers"`
	EnableSharedDeviceControl       bool     `json:"EnableSharedDeviceControl"`
}

// UserConfiguration is the subset of per-user settings clients read.
type UserConfiguration struct {
	PlayDefaultAudioTrack      bool     `json:"PlayDefaultAudioTrack"`
	SubtitleMode               string   `json:"SubtitleMode"`
	HidePlayedInLatest         bool     `json:"HidePlayedInLatest"`
	RememberAudioSelections    bool     `json:"RememberAudioSelections"`
	RememberSubtitleSelections bool     `json:"RememberSubtitleSelections"`
	EnableNextEpisodeAutoPlay  bool     `json:"EnableNextEpisodeAutoPlay"`
	OrderedViews               []string `json:"OrderedViews"`
	LatestItemsExcludes        []string `json:"LatestItemsExcludes"`
	MyMediaExcludes            []string `json:"MyMediaExcludes"`
	GroupedFolders             []string `json:"GroupedFolders"`
}

// SessionInfo is the subset of Jellyfin's SessionInfoDto sent at login.
type SessionInfo struct {
	ID                 string `json:"Id"`
	UserID             string `json:"UserId"`
	UserName           string `json:"UserName"`
	Client             string `json:"Client"`
	DeviceID           string `json:"DeviceId"`
	DeviceName         string `json:"DeviceName"`
	ApplicationVersion string `json:"ApplicationVersion"`
	ServerID           string `json:"ServerId"`
	IsActive           bool   `json:"IsActive"`
}

// AuthenticationResult is the body of a successful AuthenticateByName.
type AuthenticationResult struct {
	User        UserDto     `json:"User"`
	SessionInfo SessionInfo `json:"SessionInfo"`
	AccessToken string      `json:"AccessToken"`
	ServerID    string      `json:"ServerId"`
}

// AuthenticateUserByName is the login request body. Pw is current; older
// clients send Password.
type AuthenticateUserByName struct {
	Username string `json:"Username"`
	Pw       string `json:"Pw"`
	Password string `json:"Password"`
}
