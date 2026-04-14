package types

// StreamingType is the transport used for an individual stream.
type StreamingType string

const (
	StreamingWiFi      StreamingType = "wifi"
	StreamingBluetooth StreamingType = "bluetooth"
)

// StreamingMode governs transport selection and fallback.
type StreamingMode string

const (
	ModeWiFiOnly                 StreamingMode = "wifi-only"
	ModeWiFiWithBluetoothFallback StreamingMode = "wifi-with-bluetooth-fallback"
	ModeBluetoothWithWiFiFallback StreamingMode = "bluetooth-with-wifi-fallback"
)
