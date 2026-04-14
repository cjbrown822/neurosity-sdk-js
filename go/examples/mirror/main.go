// mirror demonstrates teeing live focus + calm streams into Postgres via the
// SDK's mirror package.
//
// Before running:
//
//	createdb neurosity
//	psql neurosity -f mirror/schema.sql
//	NEUROSITY_EMAIL=... NEUROSITY_PASSWORD=... \
//	MIRROR_DSN=postgres://user:pw@localhost:5432/neurosity \
//	go run ./examples/mirror
//
// The example opens the DB, registers the device, and runs focus + calm
// mirrors until Ctrl-C.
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

	dsn := os.Getenv("MIRROR_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "MIRROR_DSN is required")
		os.Exit(1)
	}

	n := neurosity.New(neurosity.SDKOptions{
		AutoSelectDevice: true,
		MirrorDSN:        dsn,
	})
	if err := n.Login(ctx, types.Credentials{
		Email:    os.Getenv("NEUROSITY_EMAIL"),
		Password: os.Getenv("NEUROSITY_PASSWORD"),
	}); err != nil {
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(1)
	}
	defer n.Logout(context.Background())

	w := n.Mirror()
	if w == nil {
		fmt.Fprintln(os.Stderr, "mirror unavailable (check DSN)")
		os.Exit(1)
	}

	focus, err := n.Focus(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "focus:", err)
		os.Exit(1)
	}
	calm, err := n.Calm(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "calm:", err)
		os.Exit(1)
	}

	w.MirrorFocus(ctx, focus)
	w.MirrorCalm(ctx, calm)

	fmt.Println("mirror running — press Ctrl-C to stop")
	<-ctx.Done()
}
