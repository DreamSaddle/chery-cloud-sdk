package cherysdk

import (
	"context"
	"fmt"
)

type TripParams struct {
	searchDate  string // yyyy-MM-dd
	switchState int    // 行程开关 0=关闭 1=开启
}

func (c *Client) tripRecord(ctx context.Context, vin, kind string, params TripParams) (any, error) {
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
	} else if kind == "oneDay" {
		if params.searchDate == "" {
			return nil, fmt.Errorf("onDay kind requires searchDate")
		}
		body["searchDate"] = params.searchDate
	} else if kind == "switchOperate" {
		if err = c.ensureSDK(ctx); err != nil {
			return nil, err
		}
		user := text(c.session.SDK["dtspUserId"])
		if user == "" {
			return nil, fmt.Errorf("SDK session has no dtspUserId")
		}
		body["userId"] = user
		body["switchState"] = params.switchState
	}
	return c.dtsp(ctx, "/cheryAppData/vehicleTripRecord/"+kind, body)
}

// TripRecordState reads settings without changing recording or location switches.
func (c *Client) TripRecordState(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "switchData", TripParams{})
}
func (c *Client) LastTrip(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "lastTime", TripParams{})
}

// LastTripDetail returns raw detail including sensitive coordinate points.
func (c *Client) LastTripDetail(ctx context.Context, vin string) (any, error) {
	return c.tripRecord(ctx, vin, "lastTimeDetailed", TripParams{})
}

// OneDayTrips 查询单日行程记录
func (c *Client) OneDayTrips(ctx context.Context, vin, searchDate string) (any, error) {
	return c.tripRecord(ctx, vin, "oneDay", TripParams{searchDate: searchDate})
}

// SwitchOperate 设置行程开关
func (c *Client) SwitchOperate(ctx context.Context, vin string, switchState int) (any, error) {
	return c.tripRecord(ctx, vin, "switchOperate", TripParams{switchState: switchState})
}
