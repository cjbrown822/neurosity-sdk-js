# Neurosity SDK for Go

A Go port of [`@neurosity/sdk`](https://www.npmjs.com/package/@neurosity/sdk) — a real-time client for Neurosity EEG headsets (Crown, Notion). Streams brainwaves, focus/calm predictions, accelerometer, signal quality and device status; dispatches device actions; manages OAuth + API keys.

Module path: `github.com/cjbrown822/neurosity-sdk-go`

```go
go get github.com/cjbrown822/neurosity-sdk-go
```

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "os"

    neurosity "github.com/cjbrown822/neurosity-sdk-go"
    "github.com/cjbrown822/neurosity-sdk-go/types"
)

func main() {
    ctx := context.Background()
    n := neurosity.New(neurosity.SDKOptions{AutoSelectDevice: true})

    if err := n.Login(ctx, types.Credentials{
        Email:    os.Getenv("NEUROSITY_EMAIL"),
        Password: os.Getenv("NEUROSITY_PASSWORD"),
    }); err != nil {
        panic(err)
    }
    defer n.Logout(context.Background())

    focus, err := n.Focus(ctx)
    if err != nil { panic(err) }
    for ev := range focus {
        if ev.Err != nil { continue }
        fmt.Printf("focus = %.3f\n", ev.Value.Probability)
    }
}
```

## Differences from the JS SDK

| Area | JS SDK | Go port |
| --- | --- | --- |
| Streams | RxJS `Observable<T>` | `<-chan types.Event[T]` paired with `context.Context` |
| Firebase | Official `firebase` SDK | Custom Identity Toolkit REST (`cloud/auth.go`) + RTDB SSE (`cloud/rtdb.go`) — no `firebase-admin`/`firebase-js` |
| Bluetooth | Web Bluetooth + React Native | `bluetooth.Transport` interface; stub included, wire a `tinygo.org/x/bluetooth` implementation for real BLE (desktop only — no iOS/Android) |
| Persistence | None | Optional Postgres mirror (`mirror/schema.sql`, `SDKOptions.MirrorDSN`) — real devices still publish to Firebase; this is an additional local sink |

Transport routing (`SDKOptions.StreamingMode`) is preserved:

- `ModeWiFiOnly` (default)
- `ModeWiFiWithBluetoothFallback`
- `ModeBluetoothWithWiFiFallback`

## Authentication

All four JS auth modes work:

```go
// Email + password
n.Login(ctx, types.Credentials{Email: "you@x.com", Password: "…"})
// Custom token (from your backend)
n.Login(ctx, types.Credentials{CustomToken: "…"})
// OAuth ID token
n.Login(ctx, types.Credentials{IDToken: "…", ProviderID: "google.com"})
// Neurosity API key
n.Login(ctx, types.Credentials{APIKey: "NEU-…"})
```

## Postgres mirror

Every observed stream event can be teed into Postgres for local history.

```
createdb neurosity
psql neurosity -f mirror/schema.sql

MIRROR_DSN=postgres://user:pw@localhost:5432/neurosity go run ./examples/mirror
```

Enable it by setting `SDKOptions.MirrorDSN`. The SDK uses `database/sql` with no driver preference — register your own (pgx/stdlib, lib/pq) via a blank import.

## Bluetooth

The bundled `bluetooth.StubTransport` errors on every call — it is only there so the package builds without pulling in OS-specific BLE libraries. To enable BLE:

1. Implement `bluetooth.Transport` (the interface is 7 methods) against your platform's BLE stack. `tinygo.org/x/bluetooth` works for Linux/macOS/Windows desktop.
2. Fill in the UUIDs from `@neurosity/ipk` (proprietary — copy `BLUETOOTH_PRIMARY_SERVICE_UUID_STRING` and `BLUETOOTH_CHARACTERISTICS`) into a `bluetooth.UUIDs` value.
3. `n.SetBluetoothTransport(myTransport, myUUIDs)` before any stream method.

iOS/Android BLE (the JS SDK's React Native transport) are not supported.

## Examples

- `examples/brainwaves` — raw EEG epochs
- `examples/focus` — focus probability
- `examples/calm` — calm probability
- `examples/status` — battery / state / wifi
- `examples/signalquality` — per-channel signal quality
- `examples/dispatchaction` — round-trip timesync action
- `examples/mirror` — Postgres tee
- `examples/bluetooth` — BLE stub demo

## Package layout

```
.
├── neurosity.go          # Neurosity facade + StreamingMode router
├── options.go            # SDKOptions
├── types/                # brainwaves, focus, calm, status, …
├── cloud/                # Firebase transport (Identity Toolkit + RTDB SSE)
├── bluetooth/            # BLE transport + decoders (stub + pluggable Transport)
├── timesync/             # client-device clock offset sampler
├── oauth/                # Neurosity-mediated OAuth helpers
├── mirror/               # Postgres mirror (schema.sql + Writer)
├── internal/
│   ├── httpx/            # shared JSON HTTP client
│   └── reactive/         # Subject / ReplaySubject for internal fan-out
└── examples/
```

## Status

Ported from `@neurosity/sdk` v7.1.0.

- ✅ Cloud auth (email/password, custom token, OAuth ID token, API key)
- ✅ RTDB REST + SSE (listen, read, write, push, delete)
- ✅ Streams: brainwaves (raw/unfiltered/PSD/powerByBand), focus, calm, accelerometer, signalQuality, signalQualityV2, status, kinesis
- ✅ DispatchAction with response await
- ✅ ChangeSettings
- ✅ Device add/remove/select
- ✅ Cloud Functions: createCustomToken, createApiKey, removeApiKey, createBluetoothToken
- ✅ OAuth URL + token exchange helpers
- ✅ Timesync (100-sample burst, 60s heartbeat, outlier filtering)
- ✅ Bluetooth transport scaffolding + binary / CSV / JSON decoders + chunk stitching
- ✅ Postgres mirror

Not ported:

- React Native BLE transport (platform-specific)
- Web Bluetooth transport (platform-specific)
- JS SDK's Firebase Firestore paths (experiments are via RTDB in the Go port)
- JS SDK's deprecated Subscriptions metric API (superseded by direct observables)

## License

MIT — matches upstream.
