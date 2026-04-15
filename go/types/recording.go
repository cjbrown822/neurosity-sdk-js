package types

import "context"

// RecordingOptions describes a fixed-duration recording.
type RecordingOptions struct {
	Name         string `json:"name,omitempty"`
	Label        string `json:"label"`
	Duration     int64  `json:"duration"` // milliseconds, max 1_800_000
	ExperimentID string `json:"experimentId,omitempty"`
}

// StartRecordingOptions describes a manually-stopped recording with a cap.
type StartRecordingOptions struct {
	Name         string `json:"name,omitempty"`
	Label        string `json:"label"`
	MaxDuration  int64  `json:"maxDuration"` // milliseconds, max 1_800_000
	ExperimentID string `json:"experimentId,omitempty"`
}

// RecordingResult is returned once a recording terminates.
type RecordingResult struct {
	Ok          bool   `json:"ok"`
	ID          string `json:"id,omitempty"`
	CloudUpload bool   `json:"cloudUpload,omitempty"`
	Error       string `json:"error,omitempty"`
}

// RecordingHandle controls an in-progress recording. Elapsed emits roughly once
// per second with the milliseconds elapsed since Start.
type RecordingHandle interface {
	Elapsed(ctx context.Context) <-chan int64
	Stop(ctx context.Context) (RecordingResult, error)
	Cancel(ctx context.Context) error
	Result() <-chan RecordingResult
}
