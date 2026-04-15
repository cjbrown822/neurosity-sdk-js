package bluetooth

import (
	"context"
	"errors"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// StubTransport is a no-op Transport that returns errors for everything. It
// exists so consumers who never opt into Bluetooth can build and test without
// pulling in tinygo.org/x/bluetooth (which needs libdbus on Linux, CoreBluetooth
// frameworks on macOS, etc.).
//
// To enable real BLE, implement Transport against tinygo.org/x/bluetooth and
// swap this out. See docs/bluetooth.md.
type StubTransport struct{}

// NewStubTransport returns a StubTransport.
func NewStubTransport() *StubTransport { return &StubTransport{} }

var errNotImplemented = errors.New("bluetooth: stub transport — wire a real Transport to use BLE")

// Type returns TransportTinyGo as a placeholder.
func (s *StubTransport) Type() TransportType { return TransportTinyGo }

// Connect returns errNotImplemented.
func (s *StubTransport) Connect(ctx context.Context, nickname string) error {
	return errNotImplemented
}

// Disconnect is a no-op.
func (s *StubTransport) Disconnect(ctx context.Context) error { return nil }

// Connection immediately emits disconnected and closes.
func (s *StubTransport) Connection(ctx context.Context) <-chan ConnectionState {
	ch := make(chan ConnectionState, 1)
	ch <- ConnectionDisconnected
	close(ch)
	return ch
}

// SubscribeCharacteristic returns an error.
func (s *StubTransport) SubscribeCharacteristic(ctx context.Context, name CharacteristicName) (<-chan []byte, error) {
	return nil, errNotImplemented
}

// ReadCharacteristic returns an error.
func (s *StubTransport) ReadCharacteristic(ctx context.Context, name CharacteristicName) ([]byte, error) {
	return nil, errNotImplemented
}

// WriteCharacteristic returns an error.
func (s *StubTransport) WriteCharacteristic(ctx context.Context, name CharacteristicName, data []byte) error {
	return errNotImplemented
}

// DispatchAction returns an error.
func (s *StubTransport) DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error) {
	return types.ActionResponse{}, errNotImplemented
}
