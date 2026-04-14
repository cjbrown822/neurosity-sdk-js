package types

// BrainwavesLabel selects which brainwaves stream to subscribe to.
// Mirrors src/types/brainwaves.ts BrainwavesLabel.
type BrainwavesLabel string

const (
	BrainwavesRaw           BrainwavesLabel = "raw"
	BrainwavesRawUnfiltered BrainwavesLabel = "rawUnfiltered"
	BrainwavesPowerByBand   BrainwavesLabel = "powerByBand"
	BrainwavesPSD           BrainwavesLabel = "psd"
)

// AmplitudeByChannel is a slice of per-channel sample slices.
type AmplitudeByChannel [][]float64

// BaseInfo describes sampling context shared by every brainwave stream.
type BaseInfo struct {
	SamplingRate float64  `json:"samplingRate"`
	StartTime    float64  `json:"startTime"`
	ChannelNames []string `json:"channelNames"`
}

// EpochInfo is BaseInfo plus an optional notch frequency.
type EpochInfo struct {
	BaseInfo
	NotchFrequency string `json:"notchFrequency,omitempty"`
}

// Epoch is one filtered brainwaves frame.
type Epoch struct {
	Data AmplitudeByChannel `json:"data"`
	Info EpochInfo          `json:"info"`
}

// RawUnfilteredEpochInfo currently matches BaseInfo.
type RawUnfilteredEpochInfo = BaseInfo

// RawUnfilteredEpoch is one raw (no filters applied) brainwaves frame.
type RawUnfilteredEpoch struct {
	Data AmplitudeByChannel     `json:"data"`
	Info RawUnfilteredEpochInfo `json:"info"`
}

// PSDByChannel is per-channel power spectrum arrays.
type PSDByChannel [][]float64

// PSDInfo is BaseInfo plus the notch frequency applied pre-FFT.
type PSDInfo struct {
	BaseInfo
	NotchFrequency string `json:"notchFrequency"`
}

// PSD is a power-spectral-density frame.
type PSD struct {
	Label string       `json:"label"` // always "psd"
	PSD   PSDByChannel `json:"psd"`
	Freqs []float64    `json:"freqs"`
	Info  PSDInfo      `json:"info"`
}

// BandName identifies a frequency band.
type BandName string

const (
	BandGamma BandName = "gamma"
	BandBeta  BandName = "beta"
	BandAlpha BandName = "alpha"
	BandTheta BandName = "theta"
	BandDelta BandName = "delta"
)

// PowerByBand is per-channel power estimates grouped by frequency band.
type PowerByBand struct {
	Gamma []float64 `json:"gamma"`
	Beta  []float64 `json:"beta"`
	Alpha []float64 `json:"alpha"`
	Theta []float64 `json:"theta"`
	Delta []float64 `json:"delta"`
	Info  BaseInfo  `json:"info"`
}
