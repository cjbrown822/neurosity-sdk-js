package types

// UserDevice is a claimed-device record under /users/{uid}/devices.
type UserDevice struct {
	ClaimedOn int64 `json:"claimedOn"`
}

// UserDevices is keyed by deviceId.
type UserDevices map[string]UserDevice

// UserClaims is the JWT custom-claims blob (role flags etc.).
type UserClaims map[string]any
