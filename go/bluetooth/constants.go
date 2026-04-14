package bluetooth

import "time"

// These constants mirror src/api/bluetooth/constants.ts plus values sourced
// from @neurosity/ipk. The UUIDs are proprietary; real values must be copied
// from @neurosity/ipk/BLUETOOTH_CHARACTERISTICS at build time if not set via
// environment / config. The named constants below are the known characteristic
// *names* the JS SDK uses.
const (
	AndroidMaxMTU           = 512
	ReactNativeMaxByteSize  = 512
	DefaultActionTimeout    = time.Minute
	BluetoothChunkDelimiter = ";"
)

// CharacteristicName is a stable label for one BLE characteristic. UUIDs are
// looked up via ServiceUUID + the Characteristics map.
type CharacteristicName string

const (
	CharAuth               CharacteristicName = "auth"
	CharRaw                CharacteristicName = "raw"
	CharRawUnfiltered      CharacteristicName = "rawUnfiltered"
	CharPSD                CharacteristicName = "psd"
	CharPowerByBand        CharacteristicName = "powerByBand"
	CharFocus              CharacteristicName = "focus"
	CharCalm               CharacteristicName = "calm"
	CharAccelerometer      CharacteristicName = "accelerometer"
	CharSignalQuality      CharacteristicName = "signalQuality"
	CharSignalQualityV2    CharacteristicName = "signalQualityV2"
	CharStatus             CharacteristicName = "status"
	CharSettings           CharacteristicName = "settings"
	CharActions            CharacteristicName = "actions"
	CharWifiNearbyNetworks CharacteristicName = "wifiNearbyNetworks"
	CharWifiConnections    CharacteristicName = "wifiConnections"
)

// StreamingCharacteristics are those the client subscribes to for notifications.
var StreamingCharacteristics = []CharacteristicName{
	CharRaw, CharRawUnfiltered, CharPSD, CharPowerByBand,
	CharFocus, CharCalm, CharAccelerometer,
	CharSignalQuality, CharSignalQualityV2,
	CharStatus, CharSettings,
	CharWifiNearbyNetworks, CharWifiConnections,
}

// DeviceNamePrefixes is the set of BLE advertisement name prefixes we consider
// as Neurosity devices (ported from @neurosity/ipk).
var DeviceNamePrefixes = []string{"Crown-", "Notion-"}

// UUIDs holds the service + characteristic UUIDs for one hardware generation.
// Populate from @neurosity/ipk at integration time.
type UUIDs struct {
	PrimaryService  string
	Characteristics map[CharacteristicName]string
}

// DefaultUUIDs returns a placeholder set. Replace with values from
// @neurosity/ipk before use against real hardware. They are intentionally empty
// strings so that misconfiguration fails loudly.
func DefaultUUIDs() UUIDs {
	return UUIDs{
		PrimaryService:  "",
		Characteristics: map[CharacteristicName]string{},
	}
}
