package types

import (
	"encoding/json"
	"time"
)

// Action is a command pushed to /devices/{id}/actions.
type Action struct {
	Command          string          `json:"command"`
	Action           string          `json:"action"`
	Message          json.RawMessage `json:"message,omitempty"`
	ResponseRequired bool            `json:"responseRequired,omitempty"`
	// ResponseTimeout is the device-side max wait. Marshalled as milliseconds.
	ResponseTimeout time.Duration `json:"-"`
	// ResponseTimeoutMS is the field actually written to RTDB (keep Duration friendly).
	ResponseTimeoutMS int64 `json:"responseTimeout,omitempty"`
}

// ActionResponse is the value published at /devices/{id}/actions/{id}/response.
type ActionResponse struct {
	Ok      bool            `json:"ok"`
	Error   string          `json:"error,omitempty"`
	Message json.RawMessage `json:"message,omitempty"`
}
