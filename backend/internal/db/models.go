package db

import "time"

// User represents an application account.
type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	DisplayName   string    `json:"displayName"`
	PasswordHash  string    `json:"-"`
	Role          string    `json:"role"`
	TOTPSecretEnc string    `json:"-"`
	TOTPEnabled   bool      `json:"totpEnabled"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// UserCameraPermission controls granular access to a camera for non-admin users.
type UserCameraPermission struct {
	CameraID int64 `json:"cameraId"`
	CanView  bool  `json:"canView"`
	CanPTZ   bool  `json:"canPtz"`
}

// Layout stores a user's saved camera grid preset.
type Layout struct {
	ID         int64          `json:"id"`
	UserID     int64          `json:"userId"`
	Name       string         `json:"name"`
	GridConfig map[string]any `json:"gridConfig"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// Location groups cameras by physical site or integration origin.
type Location struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type"`
	Notes     string    `json:"notes"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
}

// Capabilities describes hardware features and display/control inversions exposed by a camera.
type Capabilities struct {
	PTZ                 bool `json:"ptz"`
	TwoWayAudio         bool `json:"twoWayAudio"`
	Presets             bool `json:"presets"`
	HDSD                bool `json:"hdSd"`
	InvertPTZHorizontal bool `json:"invertPtzHorizontal"`
	InvertPTZVertical   bool `json:"invertPtzVertical"`
	FlipVideoHorizontal bool `json:"flipVideoHorizontal"`
	FlipVideoVertical   bool `json:"flipVideoVertical"`
}

// NVR represents a Network Video Recorder (iCSee/XMEye, Intelbras, ONVIF) grouping channels.
type NVR struct {
	ID           int64          `json:"id"`
	LocationID   *int64         `json:"locationId"`
	LocationName string         `json:"locationName,omitempty"`
	Name         string         `json:"name"`
	Slug         string         `json:"slug"`
	Brand        string         `json:"brand"`
	Protocol     string         `json:"protocol"`
	Host         string         `json:"host"`
	Port         int            `json:"port"`
	ControlPort  int            `json:"controlPort"`
	Username     string         `json:"username"`
	PasswordEnc  string         `json:"-"`
	HasPassword  bool           `json:"hasPassword"`
	ChannelCount int            `json:"channelCount"`
	CameraCount  int            `json:"cameraCount"`
	DeviceInfo   map[string]any `json:"deviceInfo"`
	Status       string         `json:"status"`
	LastSeenAt   *time.Time     `json:"lastSeenAt"`
	Enabled      bool           `json:"enabled"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

// Camera holds camera configuration without exposing encrypted secrets in JSON.
type Camera struct {
	ID              int64        `json:"id"`
	LocationID      *int64       `json:"locationId"`
	LocationName    string       `json:"locationName,omitempty"`
	NVRID           *int64       `json:"nvrId"`
	NVRName         string       `json:"nvrName,omitempty"`
	Name            string       `json:"name"`
	Slug            string       `json:"slug"`
	Brand           string       `json:"brand"`
	StreamProtocol  string       `json:"streamProtocol"`
	ControlProtocol string       `json:"controlProtocol"`
	Host            string       `json:"host"`
	Port            int          `json:"port"`
	ControlPort     int          `json:"controlPort"`
	Username        string       `json:"username"`
	PasswordEnc     string       `json:"-"`
	HasPassword     bool         `json:"hasPassword"`
	MainStreamURI   string       `json:"mainStreamUri"`
	SubStreamURI    string       `json:"subStreamUri"`
	Channel         int          `json:"channel"`
	CloudAccountID  *int64       `json:"cloudAccountId"`
	CloudDeviceID   string       `json:"cloudDeviceId"`
	Capabilities    Capabilities `json:"capabilities"`
	Status          string       `json:"status"`
	LastSeenAt      *time.Time   `json:"lastSeenAt"`
	Enabled         bool         `json:"enabled"`
	SortOrder       int          `json:"sortOrder"`
	CreatedAt       time.Time    `json:"createdAt"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

// CameraPreset stores a saved PTZ preset position.
type CameraPreset struct {
	ID          int64     `json:"id"`
	CameraID    int64     `json:"cameraId"`
	Name        string    `json:"name"`
	PresetToken string    `json:"presetToken"`
	SortOrder   int       `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
}

// CloudAccount stores an external cloud integration such as Tuya / Smart Life.
type CloudAccount struct {
	ID             int64     `json:"id"`
	Provider       string    `json:"provider"`
	Label          string    `json:"label"`
	Region         string    `json:"region"`
	CredentialsEnc string    `json:"-"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// AuditLog records authentication, configuration, and PTZ events.
type AuditLog struct {
	ID        int64          `json:"id"`
	UserID    *int64         `json:"userId"`
	Username  string         `json:"username,omitempty"`
	CameraID  *int64         `json:"cameraId"`
	Action    string         `json:"action"`
	Details   map[string]any `json:"details"`
	IPAddress string         `json:"ipAddress"`
	CreatedAt time.Time      `json:"createdAt"`
}
