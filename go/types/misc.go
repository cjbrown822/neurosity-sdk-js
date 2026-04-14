package types

// TrainingRecording describes one training event.
type TrainingRecording struct {
	ExperimentID string `json:"experimentId"`
	Metric       string `json:"metric"`
	Label        string `json:"label"`
	Fit          bool   `json:"fit,omitempty"`
	Baseline     bool   `json:"baseline,omitempty"`
	Timestamp    int64  `json:"timestamp,omitempty"`
}

// Marker is a free-form session annotation.
type Marker struct {
	Label     string `json:"label"`
	Timestamp int64  `json:"timestamp"`
}

// Experiment is the metadata record for a recorded experiment session.
type Experiment struct {
	DeviceID    string   `json:"deviceId"`
	ID          string   `json:"id"`
	Labels      []string `json:"labels"`
	Name        string   `json:"name"`
	Timestamp   int64    `json:"timestamp"`
	TotalTrials int      `json:"totalTrials"`
	UserID      string   `json:"userId"`
}
