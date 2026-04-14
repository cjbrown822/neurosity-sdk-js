package types

// Kinesis is a motor-intent prediction for a specific trained label.
type Kinesis struct {
	Metric      string  `json:"metric"` // always "kinesis"
	Label       string  `json:"label"`
	Probability float64 `json:"probability"`
	Timestamp   int64   `json:"timestamp"`
}
