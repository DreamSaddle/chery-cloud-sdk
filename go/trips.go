package cherysdk

import (
	"context"
	"fmt"
)

func (c *Client) tripRecord(ctx context.Context, vin, kind string) (any, error) {
	car, err := c.Vehicle(ctx, vin)
	if err != nil {
		return nil, err
	}
	if text(car["platform"]) != "1" {
		return nil, fmt.Errorf("trip helpers require DTSP platform=1")
	}
	body := map[string]any{"vin": car["vin"]}
	if kind == "switchData" {
		if err = c.ensureSDK(ctx); err != nil {
			return nil, err
		}
		user := text(c.session.SDK["dtspUserId"])
		if user == "" {
			return nil, fmt.Errorf("SDK session has no dtspUserId")
		}
		body["userId"] = user
	}
	return c.dtsp(ctx, "/cheryAppData/vehicleTripRecord/"+kind, body)
}

// TripRecordState reads settings without changing recording or location switches.
func (c *Client) TripRecordState(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "switchData")
}
func (c *Client) LastTrip(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "lastTime")
}

// LastTripDetail returns raw detail including sensitive coordinate points.
func (c *Client) LastTripDetail(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "lastTimeDetailed")
}
