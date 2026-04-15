// signalquality streams per-channel signal-quality frames.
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

	sq, err := n.SignalQuality(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "signalQuality:", err)
		os.Exit(1)
	}
	for ev := range sq {
		if ev.Err != nil {
			fmt.Fprintln(os.Stderr, "stream error:", ev.Err)
			continue
		}
		for ch, q := range ev.Value {
			fmt.Printf("%s: %s (σ=%.2f)\n", ch, q.Status, q.StandardDeviation)
		}
	}
}
