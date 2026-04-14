package neurosity

import (
	"time"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// SDKOptions mirrors src/types/options.ts SDKOptions plus Go-specific knobs
// (Postgres mirror DSN, HTTP client overrides).
type SDKOptions struct {
	DeviceID         string
	AutoSelectDevice bool
	Timesync         bool
	StreamingMode    types.StreamingMode

	// MirrorDSN, when non-empty, turns on the Postgres mirror. Format: any
	// valid pgx connection string (e.g. "postgres://user:pw@host:5432/db").
	MirrorDSN string

	// HTTPTimeout applies to non-streaming cloud calls.
	HTTPTimeout time.Duration

	// Emulator fields are hidden in the JS SDK; keep for parity.
	Emulator              bool
	EmulatorHost          string
	EmulatorAuthPort      int
	EmulatorDatabasePort  int
	EmulatorFunctionsPort int
	EmulatorFirestorePort int
}

// DefaultOptions returns the same defaults the JS SDK uses.
func DefaultOptions() SDKOptions {
	return SDKOptions{
		Timesync:              false,
		AutoSelectDevice:      true,
		StreamingMode:         types.ModeWiFiOnly,
		Emulator:              false,
		EmulatorHost:          "localhost",
		EmulatorAuthPort:      9099,
		EmulatorDatabasePort:  9000,
		EmulatorFunctionsPort: 5001,
		EmulatorFirestorePort: 8080,
		HTTPTimeout:           30 * time.Second,
	}
}
