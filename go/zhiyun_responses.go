package cherysdk

import (
	"context"
	"strings"
)

// NormalizeZhiyunState keeps vendor state polarities separate from Chery NTSP.
// It omits identity, coordinates and raw data; the original response stays available.
func NormalizeZhiyunState(raw map[string]any) map[string]any {
	flag := func(v any) string {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
		if n := energyNumber(v, false); n != nil {
			if *n == 0 {
				return "0"
			}
			if *n == 1 {
				return "1"
			}
		}
		return ""
	}
	enum := func(key string, values map[string]string) string {
		v := values[flag(raw[key])]
		if v == "" {
			return "unknown"
		}
		return v
	}
	var online any
	switch flag(raw["online"]) {
	case "0":
		online = false
	case "1":
		online = true
	}
	var dataTime any
	if s, ok := raw["time"].(string); ok && len(strings.TrimSpace(s)) > 0 {
		dataTime = s
	}
	energy := (VehicleState{Values: raw}).Energy()
	return map[string]any{"schema_version": 1, "protocol": "zhiyun0300", "data_time": dataTime, "online": online,
		"door_lock": enum("doorLock", map[string]string{"0": "locked", "1": "unlocked"}),
		"engine":    enum("engineState", map[string]string{"0": "off", "1": "on"}),
		"air":       enum("airState", map[string]string{"0": "off", "1": "on"}),
		"odometer":  energyScalar(energyNumber(raw["odometer"], false)), "fuel_percent": energyScalar(energyNumber(raw["oilSurplus"], true)),
		"remaining_range": energyScalar(energyNumber(raw["mileageSurplus"], false)), "battery_percent": energyScalar(energy.BatteryPercent), "electric_range": energyScalar(energy.ElectricRange)}
}
func (r ZhiyunReceipt) Normalized() map[string]any {
	status := map[string]string{"succeeded": "success", "failed": "failed", "pending": "pending", "requires_vehicle_confirmation": "requires_vehicle_confirmation"}[r.Status]
	if status == "" {
		status = "pending"
	}
	state := NormalizeZhiyunState(r.State)
	return map[string]any{"schema_version": 1, "protocol": "zhiyun0300", "status": status, "result_code": r.Result, "message": r.Message, "data_time": state["data_time"], "succeeded": status == "success", "requires_vehicle_confirmation": status == "requires_vehicle_confirmation", "vehicle_state": state}
}
func (e *ZhiyunError) Normalized() map[string]any {
	return map[string]any{"schema_version": 1, "protocol": "zhiyun0300", "status": "error", "error_kind": e.Kind, "code": e.Code, "message": e.ServerMessage, "automatic_retry": false}
}

func (c *ZhiyunClient) NormalizedVehicleState(ctx context.Context, vin string) (map[string]any, error) {
	raw, e := c.VehicleState(ctx, vin)
	if e != nil {
		return nil, e
	}
	if zyText(raw["vin"]) != vin {
		return nil, zyError("protocol")
	}
	return NormalizeZhiyunState(raw), nil
}
