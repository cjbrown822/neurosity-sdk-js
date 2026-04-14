package types

// Focus is an AI "focus" probability prediction.
type Focus struct {
	Metric      string  `json:"metric"` // always "awareness"
	Label       string  `json:"label"`  // always "focus"
	Probability float64 `json:"probability"`
	Timestamp   int64   `json:"timestamp"`
}
