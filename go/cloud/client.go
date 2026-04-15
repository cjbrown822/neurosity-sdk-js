package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cjbrown822/neurosity-sdk-go/internal/httpx"
	"github.com/cjbrown822/neurosity-sdk-go/internal/reactive"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Client is the cloud-path transport. It owns Auth, RTDB, Functions and one
// optional Device binding.
type Client struct {
	cfg   Config
	auth  *Auth
	rtdb  *RTDB
	funcs *Functions

	mu       sync.RWMutex
	device   *Device
	deviceInfo *types.DeviceInfo

	// selectedDevice$ emits the current DeviceInfo (nil when none).
	selectedDevice *reactive.ReplaySubject[*types.DeviceInfo]

	timesyncOffset int64
}

// NewClient builds a Client from config. Httpc is used for short requests; the
// SSE listener uses its own client internally.
func NewClient(cfg Config, httpTimeout time.Duration) *Client {
	httpc := httpx.NewClient(httpTimeout)
	auth := NewAuth(cfg, httpc)
	funcs := NewFunctions(cfg, auth, httpc)
	// Wire api-key sign-in via the callable client.
	auth.callableFunc = funcs.Call
	rtdb := NewRTDB(cfg, auth, httpc.HTTP)
	return &Client{
		cfg:            cfg,
		auth:           auth,
		rtdb:           rtdb,
		funcs:          funcs,
		selectedDevice: reactive.NewReplaySubject[*types.DeviceInfo](1),
	}
}

// Auth returns the embedded auth client (useful for tests).
func (c *Client) Auth() *Auth { return c.auth }

// RTDB returns the embedded RTDB client (escape hatch).
func (c *Client) RTDB() *RTDB { return c.rtdb }

// Functions returns the embedded callable client.
func (c *Client) Functions() *Functions { return c.funcs }

// Login authenticates and (optionally) auto-selects a device.
func (c *Client) Login(ctx context.Context, creds types.Credentials) error {
	return c.auth.Login(ctx, creds)
}

// Logout clears local auth state.
func (c *Client) Logout(ctx context.Context) error {
	c.mu.Lock()
	c.device = nil
	c.deviceInfo = nil
	c.mu.Unlock()
	c.selectedDevice.Next(nil)
	return c.auth.Logout(ctx)
}

// SelectDeviceByID binds the Client to the given device if the user has
// permission.
func (c *Client) SelectDeviceByID(ctx context.Context, deviceID string) (*types.DeviceInfo, error) {
	if !c.HasDevicePermission(ctx, deviceID) {
		return nil, fmt.Errorf("access denied for device %s", deviceID)
	}
	var info types.DeviceInfo
	if err := c.rtdb.Get(ctx, fmt.Sprintf("devices/%s/info", deviceID), &info); err != nil {
		return nil, err
	}
	if info.DeviceID == "" {
		info.DeviceID = deviceID
	}
	dev := NewDevice(c.rtdb, c.funcs, deviceID)
	c.mu.Lock()
	c.device = dev
	c.deviceInfo = &info
	c.mu.Unlock()
	c.selectedDevice.Next(&info)
	return &info, nil
}

// SelectedDevice returns the currently-selected device or nil.
func (c *Client) SelectedDevice() *types.DeviceInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.deviceInfo == nil {
		return nil
	}
	cp := *c.deviceInfo
	return &cp
}

// OnDeviceChange emits whenever SelectDeviceByID is called (or device unbinds).
func (c *Client) OnDeviceChange(ctx context.Context) <-chan *types.DeviceInfo {
	return c.selectedDevice.Subscribe(ctx)
}

// CurrentDevice returns the active Device or an error if none selected.
func (c *Client) CurrentDevice() (*Device, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.device == nil {
		return nil, errors.New("no device selected; call SelectDeviceByID first")
	}
	return c.device, nil
}

// --- Stream helpers ---

func streamNamespace[T any](ctx context.Context, dev *Device, namespace string) <-chan types.Event[T] {
	out := make(chan types.Event[T], 16)
	go func() {
		defer close(out)
		for ev := range dev.OnNamespace(ctx, namespace) {
			if ev.Err != nil {
				select {
				case out <- types.Event[T]{Err: ev.Err}:
				case <-ctx.Done():
					return
				}
				continue
			}
			var v T
			if err := json.Unmarshal(ev.Value, &v); err != nil {
				select {
				case out <- types.Event[T]{Err: fmt.Errorf("decode %s: %w", namespace, err)}:
				case <-ctx.Done():
					return
				}
				continue
			}
			select {
			case out <- types.Event[T]{Value: v}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Status streams /devices/{id}/status.
func (c *Client) Status(ctx context.Context) (<-chan types.Event[types.DeviceStatus], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.DeviceStatus](ctx, dev, "status"), nil
}

// Brainwaves streams the chosen brainwaves label from /devices/{id}/brainwaves/<label>.
func (c *Client) Brainwaves(ctx context.Context, label types.BrainwavesLabel) (<-chan types.Event[types.Epoch], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.Epoch](ctx, dev, "brainwaves/"+string(label)), nil
}

// PowerByBand streams /devices/{id}/brainwaves/powerByBand.
func (c *Client) PowerByBand(ctx context.Context) (<-chan types.Event[types.PowerByBand], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.PowerByBand](ctx, dev, "brainwaves/powerByBand"), nil
}

// PSD streams /devices/{id}/brainwaves/psd.
func (c *Client) PSD(ctx context.Context) (<-chan types.Event[types.PSD], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.PSD](ctx, dev, "brainwaves/psd"), nil
}

// Focus streams /devices/{id}/awareness/focus.
func (c *Client) Focus(ctx context.Context) (<-chan types.Event[types.Focus], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.Focus](ctx, dev, "awareness/focus"), nil
}

// Calm streams /devices/{id}/awareness/calm.
func (c *Client) Calm(ctx context.Context) (<-chan types.Event[types.Calm], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.Calm](ctx, dev, "awareness/calm"), nil
}

// Accelerometer streams /devices/{id}/accelerometer.
func (c *Client) Accelerometer(ctx context.Context) (<-chan types.Event[types.Accelerometer], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.Accelerometer](ctx, dev, "accelerometer"), nil
}

// SignalQuality streams /devices/{id}/signalQuality.
func (c *Client) SignalQuality(ctx context.Context) (<-chan types.Event[types.SignalQuality], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.SignalQuality](ctx, dev, "signalQuality"), nil
}

// SignalQualityV2 streams /devices/{id}/signalQualityV2.
func (c *Client) SignalQualityV2(ctx context.Context) (<-chan types.Event[types.SignalQualityV2], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.SignalQualityV2](ctx, dev, "signalQualityV2"), nil
}

// Kinesis streams /devices/{id}/kinesis/<label>.
func (c *Client) Kinesis(ctx context.Context, label string) (<-chan types.Event[types.Kinesis], error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil, err
	}
	return streamNamespace[types.Kinesis](ctx, dev, "kinesis/"+label), nil
}

// DispatchAction forwards to the selected device.
func (c *Client) DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error) {
	dev, err := c.CurrentDevice()
	if err != nil {
		return types.ActionResponse{}, err
	}
	return dev.DispatchAction(ctx, a)
}

// ChangeSettings forwards to the selected device.
func (c *Client) ChangeSettings(ctx context.Context, s types.Settings) error {
	dev, err := c.CurrentDevice()
	if err != nil {
		return err
	}
	return dev.ChangeSettings(ctx, s)
}

// Disconnect removes per-client RTDB state.
func (c *Client) Disconnect(ctx context.Context) error {
	dev, err := c.CurrentDevice()
	if err != nil {
		return nil
	}
	return dev.Disconnect(ctx)
}

// SetTimesyncOffset sets the offset used by Timestamp().
func (c *Client) SetTimesyncOffset(offset int64) {
	c.mu.Lock()
	c.timesyncOffset = offset
	c.mu.Unlock()
}

// Timestamp returns the current time adjusted by the last timesync offset, in
// epoch milliseconds.
func (c *Client) Timestamp() int64 {
	c.mu.RLock()
	off := c.timesyncOffset
	c.mu.RUnlock()
	return time.Now().UnixMilli() + off
}
