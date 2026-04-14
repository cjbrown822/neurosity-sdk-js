package cloud

import (
	"context"
	"fmt"
	"regexp"
	"sort"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// GetUserDevices returns the DeviceInfo list for all devices claimed by the
// current user, sorted by claimedOn ascending (matches JS SDK order).
func (c *Client) GetUserDevices(ctx context.Context) ([]types.DeviceInfo, error) {
	uid := c.auth.UID()
	if uid == "" {
		return nil, fmt.Errorf("not logged in")
	}
	var claimed types.UserDevices
	if err := c.rtdb.Get(ctx, fmt.Sprintf("users/%s/devices", uid), &claimed); err != nil {
		return nil, err
	}
	type pair struct {
		id  string
		on  int64
	}
	order := make([]pair, 0, len(claimed))
	for id, ud := range claimed {
		order = append(order, pair{id: id, on: ud.ClaimedOn})
	}
	sort.Slice(order, func(i, j int) bool { return order[i].on < order[j].on })

	infos := make([]types.DeviceInfo, 0, len(order))
	for _, p := range order {
		var info types.DeviceInfo
		if err := c.rtdb.Get(ctx, fmt.Sprintf("devices/%s/info", p.id), &info); err != nil {
			continue
		}
		if info.DeviceID == "" {
			info.DeviceID = p.id
		}
		infos = append(infos, info)
	}
	return infos, nil
}

var deviceIDRe = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)

// AddDevice claims the given device for the current user.
func (c *Client) AddDevice(ctx context.Context, deviceID string) error {
	if !deviceIDRe.MatchString(deviceID) {
		return fmt.Errorf("device id %q is incorrectly formatted (want 32 hex chars)", deviceID)
	}
	uid := c.auth.UID()
	if uid == "" {
		return fmt.Errorf("not logged in")
	}
	// Verify the device isn't already claimed.
	var claimedBy string
	_ = c.rtdb.Get(ctx, fmt.Sprintf("devices/%s/status/claimedBy", deviceID), &claimedBy)
	if claimedBy != "" {
		return fmt.Errorf("device %s is already claimed", deviceID)
	}
	// Multi-location update (JS uses a single multi-path update).
	updates := map[string]any{
		fmt.Sprintf("devices/%s/status/claimedBy", deviceID): uid,
		fmt.Sprintf("users/%s/devices/%s", uid, deviceID):    map[string]any{"claimedOn": map[string]string{".sv": "timestamp"}},
	}
	return c.rtdb.Patch(ctx, "", updates)
}

// RemoveDevice unclaims the device for the current user.
func (c *Client) RemoveDevice(ctx context.Context, deviceID string) error {
	uid := c.auth.UID()
	if uid == "" {
		return fmt.Errorf("not logged in")
	}
	if err := c.rtdb.Remove(ctx, fmt.Sprintf("devices/%s/status/claimedBy", deviceID)); err != nil {
		return err
	}
	if err := c.rtdb.Remove(ctx, fmt.Sprintf("users/%s/devices/%s", uid, deviceID)); err != nil {
		return err
	}
	return nil
}

// HasDevicePermission returns true if the current user can read the device's
// info node. Mirrors JS SDK hasDevicePermission().
func (c *Client) HasDevicePermission(ctx context.Context, deviceID string) bool {
	var info types.DeviceInfo
	return c.rtdb.Get(ctx, fmt.Sprintf("devices/%s/info", deviceID), &info) == nil
}
