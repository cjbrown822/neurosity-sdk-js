package bluetooth

import (
	"context"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// ConnectionState mirrors BLUETOOTH_CONNECTION in the JS SDK.
type ConnectionState string

const (
	ConnectionDisconnected ConnectionState = "disconnected"
	ConnectionScanning     ConnectionState = "scanning"
	ConnectionConnecting   ConnectionState = "connecting"
	ConnectionConnected    ConnectionState = "connected"
)

// TransportType mirrors TRANSPORT_TYPE.
type TransportType string

const (
	TransportWeb         TransportType = "web"
	TransportReactNative TransportType = "react-native"
	TransportTinyGo      TransportType = "tinygo" // Go host via tinygo.org/x/bluetooth
)

// Transport is the minimal surface needed by Client. Platform transports
// implement it. Notification streams are exposed as <-chan []byte so the
// Client can decode with the appropriate codec.
type Transport interface {
	Type() TransportType

	// Connect pairs with the given device (by nickname) and opens a GATT
	// connection. Empty nickname means "auto".
	Connect(ctx context.Context, nickname string) error
	Disconnect(ctx context.Context) error

	// Connection streams state changes.
	Connection(ctx context.Context) <-chan ConnectionState

	// SubscribeCharacteristic enables notifications and emits each raw
	// payload. The channel closes when ctx ends or the device disconnects.
	SubscribeCharacteristic(ctx context.Context, name CharacteristicName) (<-chan []byte, error)

	// ReadCharacteristic performs a one-shot read.
	ReadCharacteristic(ctx context.Context, name CharacteristicName) ([]byte, error)

	// WriteCharacteristic writes a value.
	WriteCharacteristic(ctx context.Context, name CharacteristicName, data []byte) error

	// DispatchAction writes to the "actions" characteristic and reads the
	// resulting response from its notify pipe.
	DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error)
}
