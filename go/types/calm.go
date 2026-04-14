package types

// Calm is an AI "calm" probability prediction.
type Calm struct {
	Metric      string  `json:"metric"` // always "awareness"
	Label       string  `json:"label"`  // always "calm"
	Probability float64 `json:"probability"`
	Timestamp   int64   `json:"timestamp"`
}
