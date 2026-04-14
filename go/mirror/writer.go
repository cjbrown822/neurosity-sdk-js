// Package mirror writes observed SDK streams into Postgres for local
// history/analysis. It uses database/sql with no driver preference — the
// caller supplies any *sql.DB (pgx/stdlib, lib/pq, etc.).
//
// Usage:
//
//	import _ "github.com/jackc/pgx/v5/stdlib"
//	db, _ := sql.Open("pgx", dsn)
//	w := mirror.New(db, "deviceID")
//	w.MirrorFocus(ctx, focusChan)
package mirror

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Writer persists events for a single device.
type Writer struct {
	db       *sql.DB
	deviceID string
	// Logger, if set, receives non-fatal write errors.
	Logger *log.Logger
}

// New returns a Writer bound to deviceID.
func New(db *sql.DB, deviceID string) *Writer {
	return &Writer{db: db, deviceID: deviceID}
}

func (w *Writer) logErr(err error) {
	if err == nil || w.Logger == nil {
		return
	}
	w.Logger.Printf("mirror: %v", err)
}

// RegisterDevice upserts a devices row.
func (w *Writer) RegisterDevice(ctx context.Context, info types.DeviceInfo) error {
	_, err := w.db.ExecContext(ctx, `
		INSERT INTO devices (device_id, nickname, channel_names, channels,
			sampling_rate, model, model_version, os_version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (device_id) DO UPDATE SET
			nickname = EXCLUDED.nickname,
			channel_names = EXCLUDED.channel_names,
			channels = EXCLUDED.channels,
			sampling_rate = EXCLUDED.sampling_rate,
			model = EXCLUDED.model,
			model_version = EXCLUDED.model_version,
			os_version = EXCLUDED.os_version
	`, info.DeviceID, info.DeviceNickname, stringArray(info.ChannelNames), info.Channels,
		info.SamplingRate, info.Model, info.ModelVersion, info.OSVersion)
	return err
}

// MirrorFocus drains focus until ctx ends or the channel closes.
func (w *Writer) MirrorFocus(ctx context.Context, in <-chan types.Event[types.Focus]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			_, err := w.db.ExecContext(ctx,
				`INSERT INTO focus (device_id, probability, device_timestamp) VALUES ($1,$2,$3)`,
				w.deviceID, ev.Value.Probability, ev.Value.Timestamp)
			w.logErr(err)
		}
	}()
}

// MirrorCalm drains calm until ctx ends or the channel closes.
func (w *Writer) MirrorCalm(ctx context.Context, in <-chan types.Event[types.Calm]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			_, err := w.db.ExecContext(ctx,
				`INSERT INTO calm (device_id, probability, device_timestamp) VALUES ($1,$2,$3)`,
				w.deviceID, ev.Value.Probability, ev.Value.Timestamp)
			w.logErr(err)
		}
	}()
}

// MirrorStatus drains status.
func (w *Writer) MirrorStatus(ctx context.Context, in <-chan types.Event[types.DeviceStatus]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			s := ev.Value
			var reason any
			if s.SleepModeReason != nil {
				reason = string(*s.SleepModeReason)
			}
			_, err := w.db.ExecContext(ctx, `
				INSERT INTO statuses (device_id, battery, charging, state, sleep_mode,
					sleep_reason, last_heartbeat, ssid)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				w.deviceID, s.Battery, s.Charging, string(s.State), s.SleepMode,
				reason, s.LastHeartbeat, s.SSID)
			w.logErr(err)
		}
	}()
}

// MirrorAccelerometer drains accelerometer frames.
func (w *Writer) MirrorAccelerometer(ctx context.Context, in <-chan types.Event[types.Accelerometer]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			a := ev.Value
			_, err := w.db.ExecContext(ctx, `
				INSERT INTO accelerometer (device_id, device_timestamp, acceleration,
					inclination, orientation, pitch, roll, x, y, z)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
				w.deviceID, a.Timestamp, a.Acceleration, a.Inclination, a.Orientation,
				a.Pitch, a.Roll, a.X, a.Y, a.Z)
			w.logErr(err)
		}
	}()
}

// MirrorPowerByBand drains power-by-band frames.
func (w *Writer) MirrorPowerByBand(ctx context.Context, in <-chan types.Event[types.PowerByBand]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			p := ev.Value
			_, err := w.db.ExecContext(ctx, `
				INSERT INTO power_by_band (device_id, gamma, beta, alpha, theta, delta, channel_names)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`,
				w.deviceID, float64Array(p.Gamma), float64Array(p.Beta), float64Array(p.Alpha),
				float64Array(p.Theta), float64Array(p.Delta), stringArray(p.Info.ChannelNames))
			w.logErr(err)
		}
	}()
}

// MirrorBrainwaves drains epoch streams. label is "raw" | "rawUnfiltered".
func (w *Writer) MirrorBrainwaves(ctx context.Context, label string, in <-chan types.Event[types.Epoch]) {
	go func() {
		for ev := range in {
			if ev.Err != nil {
				continue
			}
			e := ev.Value
			// Encode data as jsonb-like array; Postgres float8[][] literal
			// is awkward to build in Go, so use a JSON blob in a side
			// column. Here, we store as TEXT[][]-ish via pq-array of
			// per-channel rows joined into a 2-D array literal.
			_, err := w.db.ExecContext(ctx, `
				INSERT INTO brainwaves_epochs
				  (device_id, label, start_time, sampling_rate, notch_frequency,
				   channel_names, data)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`,
				w.deviceID, label, int64(e.Info.StartTime), e.Info.SamplingRate,
				e.Info.NotchFrequency, stringArray(e.Info.ChannelNames),
				float64Matrix(e.Data))
			w.logErr(err)
		}
	}()
}

// MirrorActions records each dispatched action and its response.
func (w *Writer) MirrorAction(ctx context.Context, a types.Action, resp types.ActionResponse) error {
	msgJSON := []byte("null")
	if len(a.Message) > 0 {
		msgJSON = a.Message
	}
	respJSON := []byte("null")
	if len(resp.Message) > 0 {
		respJSON = resp.Message
	}
	_, err := w.db.ExecContext(ctx, `
		INSERT INTO actions (device_id, command, action, message, response_ok,
			response_error, response_message)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		w.deviceID, a.Command, a.Action, json.RawMessage(msgJSON), resp.Ok, resp.Error, json.RawMessage(respJSON))
	return err
}

// --- minimal Postgres array literal encoders ---

type stringArray []string

func (s stringArray) Value() (driverValue, error) {
	if s == nil {
		return "{}", nil
	}
	out := "{"
	for i, v := range s {
		if i > 0 {
			out += ","
		}
		out += "\"" + escapePG(v) + "\""
	}
	return out + "}", nil
}

type float64Array []float64

func (f float64Array) Value() (driverValue, error) {
	if f == nil {
		return "{}", nil
	}
	out := "{"
	for i, v := range f {
		if i > 0 {
			out += ","
		}
		out += fmt.Sprintf("%g", v)
	}
	return out + "}", nil
}

type float64Matrix [][]float64

func (m float64Matrix) Value() (driverValue, error) {
	if m == nil {
		return "{}", nil
	}
	out := "{"
	for i, row := range m {
		if i > 0 {
			out += ","
		}
		out += "{"
		for j, v := range row {
			if j > 0 {
				out += ","
			}
			out += fmt.Sprintf("%g", v)
		}
		out += "}"
	}
	return out + "}", nil
}

// driverValue is the subset of database/sql/driver.Value we need. Defined here
// to avoid pulling in the full driver package just for the type.
type driverValue = any

func escapePG(s string) string {
	// Escape backslash and double-quote.
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' || s[i] == '"' {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(out)
}
