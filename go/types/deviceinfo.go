package types

// DeviceInfo is the static identity + capability record for a claimed device.
type DeviceInfo struct {
	DeviceID       string   `json:"deviceId"`
	DeviceNickname string   `json:"deviceNickname"`
	ChannelNames   []string `json:"channelNames"`
	Channels       int      `json:"channels"`
	SamplingRate   float64  `json:"samplingRate"`
	Manufacturer   string   `json:"manufacturer"`
	Model          string   `json:"model"`
	ModelName      string   `json:"modelName"`
	ModelVersion   string   `json:"modelVersion"`
	OSVersion      string   `json:"osVersion"`
	APIVersion     string   `json:"apiVersion"`
	Emulator       bool     `json:"emulator,omitempty"`
}

// DeviceSelector picks one DeviceInfo from the list claimed by the user.
// The built-in forms are a (key, value) match or a custom func.
type DeviceSelector func(devices []DeviceInfo) *DeviceInfo
