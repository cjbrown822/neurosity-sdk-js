// Package bluetooth is the BLE transport for the Neurosity SDK. It mirrors
// src/api/bluetooth/BluetoothClient.ts — authenticates via the "auth"
// characteristic, subscribes to streaming characteristics, and decodes
// binary/CSV/JSON payloads into the same stream types exposed by the cloud
// Client.
package bluetooth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cjbrown822/neurosity-sdk-go/bluetooth/decode"
	"github.com/cjbrown822/neurosity-sdk-go/internal/reactive"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Client is the BLE counterpart of cloud.Client. A Transport must be wired in
// to actually talk BLE — a stub Transport is fine for tests.
type Client struct {
	transport  Transport
	uuids      UUIDs
	deviceInfo types.DeviceInfo // needed for binary decoder channel count

	mu            sync.RWMutex
	authenticated *reactive.ReplaySubject[bool]
}

// NewClient builds a Client wrapping the given Transport.
func NewClient(t Transport, uuids UUIDs) *Client {
	return &Client{
		transport:     t,
		uuids:         uuids,
		authenticated: reactive.NewReplaySubject[bool](1),
	}
}

// SetDeviceInfo tells the client how many channels to expect and their names —
// used by the binary decoder. Call this after Connect().
func (c *Client) SetDeviceInfo(info types.DeviceInfo) {
	c.mu.Lock()
	c.deviceInfo = info
	c.mu.Unlock()
}

// Connect pairs with the headset.
func (c *Client) Connect(ctx context.Context, nickname string) error {
	return c.transport.Connect(ctx, nickname)
}

// Disconnect closes the transport.
func (c *Client) Disconnect(ctx context.Context) error {
	return c.transport.Disconnect(ctx)
}

// Authenticate writes a device-scoped token to the "auth" characteristic and
// reads back whether it was accepted. Call RefreshAuth every hour to mirror
// the JS SDK's token refresh.
func (c *Client) Authenticate(ctx context.Context, token string) error {
	if err := c.transport.WriteCharacteristic(ctx, CharAuth, []byte(token)); err != nil {
		return err
	}
	data, err := c.transport.ReadCharacteristic(ctx, CharAuth)
	if err != nil {
		return err
	}
	var resp struct {
		Authenticated bool  `json:"authenticated"`
		ExpiresIn     int64 `json:"expiresIn"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return fmt.Errorf("auth response: %w", err)
	}
	c.authenticated.Next(resp.Authenticated)
	if !resp.Authenticated {
		return errors.New("bluetooth: authentication rejected")
	}
	return nil
}

// RefreshAuthLoop re-authenticates every hour until ctx ends. Token is re-read
// via the caller-provided getter so the caller can fetch a fresh one via the
// cloud client's createBluetoothToken callable.
func (c *Client) RefreshAuthLoop(ctx context.Context, getToken func(context.Context) (string, error)) {
	t := time.NewTicker(55 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			tok, err := getToken(ctx)
			if err != nil {
				continue
			}
			_ = c.Authenticate(ctx, tok)
		}
	}
}

// --- streams ---

// streamJSON subscribes to a notification characteristic and decodes each
// delimited JSON frame into T.
func streamJSON[T any](ctx context.Context, t Transport, name CharacteristicName) (<-chan types.Event[T], error) {
	chunks, err := t.SubscribeCharacteristic(ctx, name)
	if err != nil {
		return nil, err
	}
	out := make(chan types.Event[T], 16)
	go func() {
		defer close(out)
		stitcher := decode.NewStitcher(BluetoothChunkDelimiter)
		for chunk := range chunks {
			for _, v := range decode.DecodeJSONChunks[T](stitcher, chunk) {
				select {
				case out <- types.Event[T]{Value: v}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}

// Brainwaves streams binary-encoded raw samples, reassembles them into Epochs
// of the configured size, and emits.
func (c *Client) Brainwaves(ctx context.Context, label types.BrainwavesLabel) (<-chan types.Event[types.Epoch], error) {
	var name CharacteristicName
	switch label {
	case types.BrainwavesRaw:
		name = CharRaw
	case types.BrainwavesRawUnfiltered:
		name = CharRawUnfiltered
	default:
		return nil, fmt.Errorf("bluetooth: unsupported brainwaves label %q (use Cloud transport for %s)", label, label)
	}
	chunks, err := c.transport.SubscribeCharacteristic(ctx, name)
	if err != nil {
		return nil, err
	}
	c.mu.RLock()
	info := types.BaseInfo{
		ChannelNames: c.deviceInfo.ChannelNames,
		SamplingRate: c.deviceInfo.SamplingRate,
	}
	channels := c.deviceInfo.Channels
	c.mu.RUnlock()

	const epochSize = 16 // matches EPOCH_BUFFER_SIZE in the JS decoder

	out := make(chan types.Event[types.Epoch], 16)
	go func() {
		defer close(out)
		var window []decode.Sample
		for chunk := range chunks {
			samples, err := decode.Decode(chunk, channels)
			if err != nil {
				select {
				case out <- types.Event[types.Epoch]{Err: err}:
				case <-ctx.Done():
					return
				}
				continue
			}
			window = append(window, samples...)
			for len(window) >= epochSize {
				ep := decode.SamplesToEpoch(window[:epochSize], info)
				window = window[epochSize:]
				select {
				case out <- types.Event[types.Epoch]{Value: ep}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}

// PowerByBand streams power-by-band frames.
func (c *Client) PowerByBand(ctx context.Context) (<-chan types.Event[types.PowerByBand], error) {
	return streamJSON[types.PowerByBand](ctx, c.transport, CharPowerByBand)
}

// PSD streams PSD frames.
func (c *Client) PSD(ctx context.Context) (<-chan types.Event[types.PSD], error) {
	return streamJSON[types.PSD](ctx, c.transport, CharPSD)
}

// Focus streams focus predictions.
func (c *Client) Focus(ctx context.Context) (<-chan types.Event[types.Focus], error) {
	return streamJSON[types.Focus](ctx, c.transport, CharFocus)
}

// Calm streams calm predictions.
func (c *Client) Calm(ctx context.Context) (<-chan types.Event[types.Calm], error) {
	return streamJSON[types.Calm](ctx, c.transport, CharCalm)
}

// Accelerometer streams accelerometer frames.
func (c *Client) Accelerometer(ctx context.Context) (<-chan types.Event[types.Accelerometer], error) {
	return streamJSON[types.Accelerometer](ctx, c.transport, CharAccelerometer)
}

// Status streams device status frames.
func (c *Client) Status(ctx context.Context) (<-chan types.Event[types.DeviceStatus], error) {
	return streamJSON[types.DeviceStatus](ctx, c.transport, CharStatus)
}

// SignalQuality streams legacy v1 signal-quality frames.
func (c *Client) SignalQuality(ctx context.Context) (<-chan types.Event[types.SignalQuality], error) {
	return streamJSON[types.SignalQuality](ctx, c.transport, CharSignalQuality)
}

// SignalQualityV2 streams the v2 signal-quality frames.
func (c *Client) SignalQualityV2(ctx context.Context) (<-chan types.Event[types.SignalQualityV2], error) {
	return streamJSON[types.SignalQualityV2](ctx, c.transport, CharSignalQualityV2)
}

// DispatchAction forwards an action to the "actions" characteristic.
func (c *Client) DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error) {
	return c.transport.DispatchAction(ctx, a)
}
