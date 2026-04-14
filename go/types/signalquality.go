package types

// ChannelQuality is the v1 signal-quality entry for a single EEG channel.
type ChannelQuality struct {
	StandardDeviation float64 `json:"standardDeviation"`
	Status            string  `json:"status"` // "great" | "good" | "bad" | "noContact"
}

// SignalQuality is keyed by channel name (e.g. "CP3", "C3", …).
type SignalQuality map[string]ChannelQuality

// SignalStatus is the v2 per-channel / overall signal-quality entry.
type SignalStatus struct {
	Score             float64 `json:"score"`
	StandardDeviation float64 `json:"standardDeviation"`
	SpectrumSlope     float64 `json:"spectrumSlope"`
	Status            string  `json:"status"` // "adequate" | "degraded"
}

// SignalQualityV2 carries both per-channel and aggregated quality metrics.
type SignalQualityV2 struct {
	Timestamp int64                   `json:"timestamp"`
	Overall   SignalStatus            `json:"overall"`
	ByChannel map[string]SignalStatus `json:"byChannel"`
}
