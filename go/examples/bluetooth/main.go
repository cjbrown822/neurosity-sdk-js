// bluetooth demonstrates the BLE transport scaffolding. With the stub
// transport bundled in the SDK, every BLE call returns an error — to actually
// stream, provide a real Transport implementation (e.g. backed by
// tinygo.org/x/bluetooth) via n.SetBluetoothTransport.
//
// See /go/README.md § "Bluetooth" for details.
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

	n := neurosity.New(neurosity.SDKOptions{
		StreamingMode: types.ModeBluetoothWithWiFiFallback,
	})

	// With the stub transport, Brainwaves() will fall back to the cloud
	// path (which requires login). Swap in a real Transport to skip Firebase
	// entirely.
	_, err := n.Brainwaves(ctx, types.BrainwavesRaw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluetooth+fallback:", err)
		os.Exit(1)
	}
	fmt.Println("bluetooth stub accepted a subscription (fallback to cloud would take over here)")
}
