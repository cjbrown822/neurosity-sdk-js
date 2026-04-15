package cloud

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/cjbrown822/neurosity-sdk-go/internal/reactive"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Device wraps RTDB access for a single headset. It mirrors
// src/api/firebase/FirebaseDevice.ts + deviceStore.ts.
type Device struct {
	rtdb     *RTDB
	funcs    *Functions
	deviceID string
	// clientID is pushed into /devices/{id}/clients/{clientID}.
	clientID string
}

// NewDevice returns a device-scoped client.
func NewDevice(rtdb *RTDB, funcs *Functions, deviceID string) *Device {
	return &Device{
		rtdb:     rtdb,
		funcs:    funcs,
		deviceID: deviceID,
		clientID: randomID(),
	}
}

// DeviceID returns the bound device ID.
func (d *Device) DeviceID() string { return d.deviceID }

// Path returns the RTDB path /devices/{id}/<segments…>.
func (d *Device) Path(segments ...string) string {
	parts := append([]string{"devices", d.deviceID}, segments...)
	return path.Join(parts...)
}

// GetInfo reads /devices/{id}/info.
func (d *Device) GetInfo(ctx context.Context) (types.DeviceInfo, error) {
	var info types.DeviceInfo
	err := d.rtdb.Get(ctx, d.Path("info"), &info)
	return info, err
}

// OnNamespace streams the value at /devices/{id}/<namespace> via SSE. Emits the
// latest value on each put/patch event; merges patches onto the last seen root.
// Errors are delivered via Event.Err.
func (d *Device) OnNamespace(ctx context.Context, namespace string) <-chan types.Event[json.RawMessage] {
	out := make(chan types.Event[json.RawMessage], 32)
	go func() {
		defer close(out)
		events := d.rtdb.Listen(ctx, d.Path(namespace))
		var current json.RawMessage
		for r := range events {
			if r.Err != nil {
				select {
				case out <- types.Event[json.RawMessage]{Err: r.Err}:
				case <-ctx.Done():
					return
				}
				continue
			}
			ev := r.Event
			switch ev.Event {
			case "put":
				// Initial put has Path == "/" with the full subtree; subsequent
				// puts with non-root paths replace that subpath. For the common
				// case of leaf streams we just forward data.
				if ev.Path == "/" || ev.Path == "" {
					current = ev.Data
				} else {
					current = mergePut(current, ev.Path, ev.Data)
				}
			case "patch":
				current = mergePatch(current, ev.Path, ev.Data)
			case "keep-alive":
				continue
			case "auth_revoked", "cancel":
				select {
				case out <- types.Event[json.RawMessage]{Err: fmt.Errorf("rtdb: %s", ev.Event)}:
				case <-ctx.Done():
				}
				return
			default:
				continue
			}
			if current == nil || string(current) == "null" {
				continue
			}
			select {
			case out <- types.Event[json.RawMessage]{Value: append(json.RawMessage(nil), current...)}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// mergePut replaces a sub-path within current with data.
func mergePut(current json.RawMessage, subPath string, data json.RawMessage) json.RawMessage {
	if subPath == "/" || subPath == "" {
		return data
	}
	base := map[string]any{}
	if len(current) > 0 {
		_ = json.Unmarshal(current, &base)
	}
	setDeep(base, splitPath(subPath), jsonToAny(data))
	out, _ := json.Marshal(base)
	return out
}

func mergePatch(current json.RawMessage, subPath string, data json.RawMessage) json.RawMessage {
	base := map[string]any{}
	if len(current) > 0 {
		_ = json.Unmarshal(current, &base)
	}
	var patch map[string]any
	if err := json.Unmarshal(data, &patch); err != nil {
		return current
	}
	target := base
	for _, seg := range splitPath(subPath) {
		child, ok := target[seg].(map[string]any)
		if !ok {
			child = map[string]any{}
			target[seg] = child
		}
		target = child
	}
	for k, v := range patch {
		target[k] = v
	}
	out, _ := json.Marshal(base)
	return out
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func setDeep(m map[string]any, path []string, v any) {
	if len(path) == 0 {
		return
	}
	for _, seg := range path[:len(path)-1] {
		child, ok := m[seg].(map[string]any)
		if !ok {
			child = map[string]any{}
			m[seg] = child
		}
		m = child
	}
	m[path[len(path)-1]] = v
}

func jsonToAny(b json.RawMessage) any {
	var v any
	_ = json.Unmarshal(b, &v)
	return v
}

// OnceNamespace reads the current value at /devices/{id}/<namespace> once.
func (d *Device) OnceNamespace(ctx context.Context, namespace string) (json.RawMessage, error) {
	var raw json.RawMessage
	err := d.rtdb.Get(ctx, d.Path(namespace), &raw)
	return raw, err
}

// ChangeSettings merges the given settings under /devices/{id}/settings.
func (d *Device) ChangeSettings(ctx context.Context, s types.Settings) error {
	return d.rtdb.Patch(ctx, d.Path("settings"), s)
}

// NextMetric sets the value at /devices/{id}/metrics/<metricName>.
func (d *Device) NextMetric(ctx context.Context, metricName string, value any) error {
	return d.rtdb.Put(ctx, d.Path("metrics", metricName), value)
}

// DispatchAction pushes an action and, if ResponseRequired, awaits the
// response at /devices/{id}/actions/{id}/response. ResponseTimeout defaults to
// 10 minutes.
func (d *Device) DispatchAction(ctx context.Context, a types.Action) (types.ActionResponse, error) {
	if a.ResponseRequired && a.ResponseTimeoutMS == 0 {
		if a.ResponseTimeout > 0 {
			a.ResponseTimeoutMS = a.ResponseTimeout.Milliseconds()
		} else {
			a.ResponseTimeoutMS = int64((10 * time.Minute).Milliseconds())
		}
	}

	actionID, err := d.rtdb.Push(ctx, d.Path("actions"), a)
	if err != nil {
		return types.ActionResponse{}, err
	}
	if !a.ResponseRequired {
		return types.ActionResponse{Ok: true}, nil
	}

	timeout := time.Duration(a.ResponseTimeoutMS) * time.Millisecond
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	events := d.rtdb.Listen(waitCtx, d.Path("actions", actionID, "response"))
	for r := range events {
		if r.Err != nil {
			continue
		}
		ev := r.Event
		if ev.Event != "put" && ev.Event != "patch" {
			continue
		}
		if len(ev.Data) == 0 || string(ev.Data) == "null" {
			continue
		}
		var resp types.ActionResponse
		if err := json.Unmarshal(ev.Data, &resp); err != nil {
			// raw message if it's not our envelope
			resp = types.ActionResponse{Ok: true, Message: ev.Data}
		}
		// Best-effort cleanup.
		_ = d.rtdb.Remove(context.Background(), d.Path("actions", actionID))
		return resp, nil
	}
	_ = d.rtdb.Remove(context.Background(), d.Path("actions", actionID))
	if errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
		return types.ActionResponse{}, fmt.Errorf("action response timed out after %s", timeout)
	}
	return types.ActionResponse{}, errors.New("action response stream closed")
}

// CreateBluetoothToken calls the createBluetoothToken cloud function, scoped
// to this device.
func (d *Device) CreateBluetoothToken(ctx context.Context) (string, error) {
	return d.funcs.CreateBluetoothToken(ctx, d.deviceID)
}

// GetTimesync dispatches the timesync action and returns the device-reported
// epoch-millis timestamp.
func (d *Device) GetTimesync(ctx context.Context) (int64, error) {
	resp, err := d.DispatchAction(ctx, types.Action{
		Command:          "timesync",
		Action:           "get",
		ResponseRequired: true,
		ResponseTimeout:  250 * time.Millisecond,
	})
	if err != nil {
		return 0, err
	}
	var payload struct {
		Timestamp int64 `json:"timestamp"`
	}
	if len(resp.Message) > 0 {
		_ = json.Unmarshal(resp.Message, &payload)
	}
	return payload.Timestamp, nil
}

// Disconnect removes this client's entry under /clients/{clientID}.
func (d *Device) Disconnect(ctx context.Context) error {
	return d.rtdb.Remove(ctx, d.Path("clients", d.clientID))
}

// Heartbeat registers this client under /clients/{clientID} with a timestamp.
// Callers typically run Heartbeat at login; onDisconnect semantics require
// Firebase's connection state, which RTDB REST doesn't expose — we approximate
// by overwriting the timestamp and letting the JS cleanup server sweep.
func (d *Device) Heartbeat(ctx context.Context) error {
	return d.rtdb.Put(ctx, d.Path("clients", d.clientID), time.Now().UnixMilli())
}

// subscribeReplay is a small helper used by the top-level CloudClient to wire
// a namespace stream into a ReplaySubject.
func (d *Device) subscribeReplay(ctx context.Context, namespace string) *reactive.ReplaySubject[json.RawMessage] {
	s := reactive.NewReplaySubject[json.RawMessage](8)
	go func() {
		defer s.Close()
		for ev := range d.OnNamespace(ctx, namespace) {
			if ev.Err != nil {
				continue
			}
			s.Next(ev.Value)
		}
	}()
	return s
}

func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
