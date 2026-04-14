// status streams device status.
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

	status, err := n.Status(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "status:", err)
		os.Exit(1)
	}
	for ev := range status {
		if ev.Err != nil {
			fmt.Fprintln(os.Stderr, "stream error:", ev.Err)
			continue
		}
		s := ev.Value
		fmt.Printf("state=%s battery=%.0f%% charging=%v ssid=%s\n",
			s.State, s.Battery, s.Charging, s.SSID)
	}
}
