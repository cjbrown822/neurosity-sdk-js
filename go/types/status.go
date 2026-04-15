package types

// Status is the device's high-level lifecycle state.
type Status string

const (
	StatusOnline      Status = "online"
	StatusOffline     Status = "offline"
	StatusUpdating    Status = "updating"
	StatusBooting     Status = "booting"
	StatusShuttingOff Status = "shuttingOff"
)

// SleepModeReason is why the device entered sleep.
type SleepModeReason string

const (
	SleepModeUpdating SleepModeReason = "updating"
	SleepModeCharging SleepModeReason = "charging"
)

// DeviceStatus is the value published on /devices/{id}/status.
type DeviceStatus struct {
	Battery         float64          `json:"battery"`
	Charging        bool             `json:"charging"`
	State           Status           `json:"state"`
	SleepMode       bool             `json:"sleepMode"`
	SleepModeReason *SleepModeReason `json:"sleepModeReason"`
	LastHeartbeat   int64            `json:"lastHeartbeat"`
	SSID            string           `json:"ssid"`
}
