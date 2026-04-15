package types

// Accelerometer is one reading from the headset's onboard IMU.
type Accelerometer struct {
	Timestamp    int64   `json:"timestamp"`
	Acceleration float64 `json:"acceleration"`
	Inclination  float64 `json:"inclination"`
	Orientation  float64 `json:"orientation"`
	Pitch        float64 `json:"pitch"`
	Roll         float64 `json:"roll"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	Z            float64 `json:"z"`
}
