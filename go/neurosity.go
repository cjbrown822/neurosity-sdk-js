// Package neurosity is a Go port of @neurosity/sdk. The top-level Neurosity
// struct is the main entry point and routes stream subscriptions over the
// cloud (Firebase) or Bluetooth transport based on SDKOptions.StreamingMode.
//
// Usage:
//
//	ctx := context.Background()
//	n := neurosity.New(neurosity.SDKOptions{AutoSelectDevice: true})
//	if err := n.Login(ctx, types.Credentials{Email: "x", Password: "y"}); err != nil { ... }
//	focus, _ := n.Focus(ctx)
//	for ev := range focus {
//	    fmt.Println(ev.Value.Probability)
//	}
package neurosity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/cjbrown822/neurosity-sdk-go/bluetooth"
	"github.com/cjbrown822/neurosity-sdk-go/cloud"
	"github.com/cjbrown822/neurosity-sdk-go/mirror"
	"github.com/cjbrown822/neurosity-sdk-go/timesync"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Neurosity is the SDK facade. Its methods return <-chan types.Event[T] for
// streams and errors for one-shot operations.
type Neurosity struct {
	opts SDKOptions

	cloud *cloud.Client
	ble   *bluetooth.Client

	timesync *timesync.Timesync
	mirror   *mirror.Writer
	mirrorDB *sql.DB
}

// New creates a Neurosity instance. No network calls happen until Login.
func New(opts SDKOptions) *Neurosity {
	merged := DefaultOptions()
	if opts.DeviceID != "" {
		merged.DeviceID = opts.DeviceID
	}
	merged.AutoSelectDevice = opts.AutoSelectDevice
	merged.Timesync = opts.Timesync
	if opts.StreamingMode != "" {
		merged.StreamingMode = opts.StreamingMode
	}
	if opts.MirrorDSN != "" {
		merged.MirrorDSN = opts.MirrorDSN
	}
	if opts.HTTPTimeout > 0 {
		merged.HTTPTimeout = opts.HTTPTimeout
	}

	cfg := cloud.Default()
	return &Neurosity{
		opts:  merged,
		cloud: cloud.NewClient(cfg, merged.HTTPTimeout),
	}
}

// Cloud exposes the cloud client (escape hatch for users who need direct RTDB
// / Functions / Auth access).
func (n *Neurosity) Cloud() *cloud.Client { return n.cloud }

// Bluetooth returns the BLE client, constructing one with the stub transport
// on first access. Callers wanting real BLE should call SetBluetoothTransport.
func (n *Neurosity) Bluetooth() *bluetooth.Client {
	if n.ble == nil {
		n.ble = bluetooth.NewClient(bluetooth.NewStubTransport(), bluetooth.DefaultUUIDs())
	}
	return n.ble
}

// SetBluetoothTransport swaps in a real BLE transport (e.g. a tinygo-backed
// implementation). Must be called before any BLE stream method.
func (n *Neurosity) SetBluetoothTransport(t bluetooth.Transport, uuids bluetooth.UUIDs) {
	n.ble = bluetooth.NewClient(t, uuids)
}

// Login authenticates and, if AutoSelectDevice is set (or DeviceID is set),
// selects a device automatically.
func (n *Neurosity) Login(ctx context.Context, c types.Credentials) error {
	if err := n.cloud.Login(ctx, c); err != nil {
		return err
	}
	if n.opts.DeviceID != "" {
		if _, err := n.cloud.SelectDeviceByID(ctx, n.opts.DeviceID); err != nil {
			return fmt.Errorf("select device %s: %w", n.opts.DeviceID, err)
		}
	} else if n.opts.AutoSelectDevice {
		devs, err := n.cloud.GetUserDevices(ctx)
		if err != nil {
			return fmt.Errorf("getUserDevices: %w", err)
		}
		if len(devs) == 0 {
			return errors.New("no devices claimed by this account")
		}
		if _, err := n.cloud.SelectDeviceByID(ctx, devs[0].DeviceID); err != nil {
			return err
		}
	}

	// Bring up optional subsystems.
	if n.opts.Timesync {
		dev, err := n.cloud.CurrentDevice()
		if err == nil {
			n.timesync = timesync.New(timesync.Options{
				GetDeviceTime: dev.GetTimesync,
			})
			n.timesync.Start(ctx)
		}
	}
	if n.opts.MirrorDSN != "" {
		if err := n.startMirror(ctx); err != nil {
			return fmt.Errorf("start mirror: %w", err)
		}
	}

	return nil
}

func (n *Neurosity) startMirror(ctx context.Context) error {
	db, err := sql.Open("pgx", n.opts.MirrorDSN)
	if err != nil {
		// Fall back to lib/pq driver name if pgx isn't registered.
		db, err = sql.Open("postgres", n.opts.MirrorDSN)
		if err != nil {
			return err
		}
	}
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	info := n.cloud.SelectedDevice()
	if info == nil {
		return errors.New("mirror needs a selected device")
	}
	n.mirrorDB = db
	n.mirror = mirror.New(db, info.DeviceID)
	return n.mirror.RegisterDevice(ctx, *info)
}

// Logout clears local auth state and closes the mirror db if open.
func (n *Neurosity) Logout(ctx context.Context) error {
	if n.mirrorDB != nil {
		_ = n.mirrorDB.Close()
		n.mirrorDB = nil
		n.mirror = nil
	}
	return n.cloud.Logout(ctx)
}

// GetDevices returns all devices claimed by the current user.
func (n *Neurosity) GetDevices(ctx context.Context) ([]types.DeviceInfo, error) {
	return n.cloud.GetUserDevices(ctx)
}

// SelectDeviceByID binds the given device for subsequent stream methods.
func (n *Neurosity) SelectDeviceByID(ctx context.Context, id string) (*types.DeviceInfo, error) {
	return n.cloud.SelectDeviceByID(ctx, id)
}

// AddDevice claims a device.
func (n *Neurosity) AddDevice(ctx context.Context, deviceID string) error {
	return n.cloud.AddDevice(ctx, deviceID)
}

// RemoveDevice unclaims a device.
func (n *Neurosity) RemoveDevice(ctx context.Context, deviceID string) error {
	return n.cloud.RemoveDevice(ctx, deviceID)
}

// Timestamp returns the current client time adjusted by timesync offset.
func (n *Neurosity) Timestamp() int64 {
	if n.timesync != nil {
		return n.timesync.Timestamp()
	}
	return n.cloud.Timestamp()
}

// --- Stream routing ---

// Each stream method routes to cloud or bluetooth based on StreamingMode. With
// a *Fallback* mode, if the primary transport errors on start, the fallback is
// tried. Once a stream is open it does not switch mid-flight.

func (n *Neurosity) mode() types.StreamingMode { return n.opts.StreamingMode }

// Status streams device status.
func (n *Neurosity) Status(ctx context.Context) (<-chan types.Event[types.DeviceStatus], error) {
	return route(ctx, n, n.cloud.Status, func(ctx context.Context) (<-chan types.Event[types.DeviceStatus], error) {
		return n.Bluetooth().Status(ctx)
	})
}

// Brainwaves streams epochs (raw / rawUnfiltered).
func (n *Neurosity) Brainwaves(ctx context.Context, label types.BrainwavesLabel) (<-chan types.Event[types.Epoch], error) {
	return route(ctx, n, func(ctx context.Context) (<-chan types.Event[types.Epoch], error) {
		return n.cloud.Brainwaves(ctx, label)
	}, func(ctx context.Context) (<-chan types.Event[types.Epoch], error) {
		return n.Bluetooth().Brainwaves(ctx, label)
	})
}

// PowerByBand streams power-by-band frames.
func (n *Neurosity) PowerByBand(ctx context.Context) (<-chan types.Event[types.PowerByBand], error) {
	return route(ctx, n, n.cloud.PowerByBand, n.Bluetooth().PowerByBand)
}

// PSD streams PSD frames.
func (n *Neurosity) PSD(ctx context.Context) (<-chan types.Event[types.PSD], error) {
	return route(ctx, n, n.cloud.PSD, n.Bluetooth().PSD)
}

// Focus streams focus predictions.
func (n *Neurosity) Focus(ctx context.Context) (<-chan types.Event[types.Focus], error) {
	return route(ctx, n, n.cloud.Focus, n.Bluetooth().Focus)
}

// Calm streams calm predictions.
func (n *Neurosity) Calm(ctx context.Context) (<-chan types.Event[types.Calm], error) {
	return route(ctx, n, n.cloud.Calm, n.Bluetooth().Calm)
}

// Accelerometer streams accelerometer frames.
func (n *Neurosity) Accelerometer(ctx context.Context) (<-chan types.Event[types.Accelerometer], error) {
	return route(ctx, n, n.cloud.Accelerometer, n.Bluetooth().Accelerometer)
}

// SignalQuality streams v1 signal-quality frames.
func (n *Neurosity) SignalQuality(ctx context.Context) (<-chan types.Event[types.SignalQuality], error) {
	return route(ctx, n, n.cloud.SignalQuality, n.Bluetooth().SignalQuality)
}

// SignalQualityV2 streams v2 signal-quality frames.
func (n *Neurosity) SignalQualityV2(ctx context.Context) (<-chan types.Event[types.SignalQualityV2], error) {
	return route(ctx, n, n.cloud.SignalQualityV2, n.Bluetooth().SignalQualityV2)
}

// DispatchAction sends a command to the device.
func (n *Neurosity) DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error) {
	switch n.mode() {
	case types.ModeBluetoothWithWiFiFallback:
		if resp, err := n.Bluetooth().DispatchAction(ctx, a); err == nil {
			return resp, nil
		}
		return n.cloud.DispatchAction(ctx, a)
	default:
		resp, err := n.cloud.DispatchAction(ctx, a)
		if n.mirror != nil {
			_ = n.mirror.MirrorAction(ctx, a, resp)
		}
		return resp, err
	}
}

// ChangeSettings merges new settings at /devices/{id}/settings.
func (n *Neurosity) ChangeSettings(ctx context.Context, s types.Settings) error {
	return n.cloud.ChangeSettings(ctx, s)
}

// --- mirror tee helpers (public) ---

// EnableMirror attaches every subsequent stream subscription to the Postgres
// mirror. Requires Login to have been called with MirrorDSN. Returns an error
// if the mirror isn't initialized.
func (n *Neurosity) EnableMirror(ctx context.Context) error {
	if n.mirror == nil {
		return errors.New("mirror is not configured; set SDKOptions.MirrorDSN")
	}
	return nil
}

// Mirror returns the Postgres writer for callers who want to mirror specific
// streams (EnableMirror is opt-in rather than automatic because every stream
// tee adds a goroutine and a duplicate subscription).
func (n *Neurosity) Mirror() *mirror.Writer { return n.mirror }

// --- internals ---

type startStream[T any] func(context.Context) (<-chan types.Event[T], error)

func route[T any](ctx context.Context, n *Neurosity, wifi, ble startStream[T]) (<-chan types.Event[T], error) {
	switch n.mode() {
	case types.ModeWiFiOnly, "":
		return wifi(ctx)
	case types.ModeBluetoothWithWiFiFallback:
		if ch, err := ble(ctx); err == nil {
			return ch, nil
		}
		return wifi(ctx)
	case types.ModeWiFiWithBluetoothFallback:
		if ch, err := wifi(ctx); err == nil {
			return ch, nil
		}
		return ble(ctx)
	default:
		return wifi(ctx)
	}
}
