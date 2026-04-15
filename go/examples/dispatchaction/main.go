// dispatchaction sends a sample action to the selected device and prints the
// response envelope.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	neurosity "github.com/cjbrown822/neurosity-sdk-go"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	resp, err := n.DispatchAction(ctx, types.Action{
		Command:          "timesync",
		Action:           "get",
		ResponseRequired: true,
		ResponseTimeout:  500 * time.Millisecond,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dispatch:", err)
		os.Exit(1)
	}
	fmt.Printf("response: ok=%v err=%q message=%s\n", resp.Ok, resp.Error, string(resp.Message))
}
