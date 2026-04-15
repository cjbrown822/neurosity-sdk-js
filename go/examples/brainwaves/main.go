// brainwaves streams raw EEG epochs from the first selected device.
//
// Run with:
//
//	NEUROSITY_EMAIL=you@example.com NEUROSITY_PASSWORD=... go run ./examples/brainwaves
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	neurosity "github.com/cjbrown822/neurosity-sdk-go"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	n := neurosity.New(neurosity.SDKOptions{AutoSelectDevice: true})
	if err := n.Login(ctx, types.Credentials{
		Email:    os.Getenv("NEUROSITY_EMAIL"),
		Password: os.Getenv("NEUROSITY_PASSWORD"),
	}); err != nil {
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(1)
	}
	defer n.Logout(context.Background())

	epochs, err := n.Brainwaves(ctx, types.BrainwavesRaw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "brainwaves:", err)
		os.Exit(1)
	}
	for ev := range epochs {
		if ev.Err != nil {
			fmt.Fprintln(os.Stderr, "stream error:", ev.Err)
			continue
		}
		fmt.Printf("epoch: %d channels, %d samples/channel, startTime=%v\n",
			len(ev.Value.Data),
			func() int {
				if len(ev.Value.Data) == 0 {
					return 0
				}
				return len(ev.Value.Data[0])
			}(),
			ev.Value.Info.StartTime)
	}
}
