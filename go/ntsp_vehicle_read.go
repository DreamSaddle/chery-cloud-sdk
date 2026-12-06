package cherysdk

import (
	"context"
	"fmt"
	"regexp"
	"time"
)

var explicitNTSPVIN = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

// QueryNTSPVehicle reads an allowlisted NTSP route using an explicit VIN without
// consulting the vehicle catalog. Server-side NTSP authorization still applies.
// This transition entry point does not select a platform or permit control paths.
func (c *Client) QueryNTSPVehicle(ctx context.Context, vin, path string, params map[string]any) (any, error) {
	if !explicitNTSPVIN.MatchString(vin) {
		return nil, fmt.Errorf("explicit 17-character uppercase VIN required")
	}
	if !readPaths[path] {
		return nil, fmt.Errorf("path is not in read-only allowlist")
	}
	if supplied, exists := params["vin"]; exists {
		value, ok := supplied.(string)
		if !ok || value != vin {
			return nil, fmt.Errorf("body VIN mismatch")
		}
	}
	body := make(map[string]any, len(params)+1)
	for key, value := range params {
		body[key] = value
	}
	body["vin"] = vin
	return c.native(ctx, path, body, "000000")
}

// ReadNTSPState is the explicit-VIN counterpart of State for NTSP-only reads.
// The returned snapshot is accepted only when it belongs to the requested VIN.
func (c *Client) ReadNTSPState(ctx context.Context, vin string) (VehicleState, error) {
	value, err := c.QueryNTSPVehicle(ctx, vin, "/asd/v1/rt/data", nil)
	if err != nil {
		return VehicleState{}, err
	}
	body, ok := value.(map[string]any)
	if !ok || body["vin"] != vin {
		return VehicleState{}, fmt.Errorf("state VIN mismatch")
	}
	return VehicleState{Values: body, FetchedAt: time.Now()}, nil
}
