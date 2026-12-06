package cherysdk

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const stspFeaturesJSON = `{"schema_version":1,"features":{"rapid_cool":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"quickCoolDown","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"rapid_heat":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"quickWarmUp","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"air_clean":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"airConditionerClean","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"high_temperature_sterilize":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"highTempKillGerms","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"green_cabin":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"GREENCABIN_AUTO","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"pet_mode":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"REMOTE_DOG_MODE","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"sentinel_mode":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"REMOTE_SENTINE_MODE","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"defense_mode":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"REMOTE_DEFENSE_MODE","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"camping_mode":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"REMOTE_CAMPING_MODE","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"vehicle_power":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"POWER_ON_OFF","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"phev_power":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"POWER_PHEV","value":{"$map":"enabled","values":{"0":2,"1":1}}}}],"air_purifier":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"AirPurifier","value":{"$map":"enabled","values":{"0":1,"1":2}}}}],"charging_flap":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"ELECTRIC_OUTER_PORT","value":{"$map":"enabled","values":{"0":1,"1":0}}}}],"charging_port_lock":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"ELE_LOCK_CHARGING_PORT_CONTROL","value":{"$map":"enabled","values":{"0":1,"1":0}}}}],"nap_mode":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"REMOTE_CAMPING_MODE","value":{"$map":"enabled","values":{"0":1,"1":0}}}}],"battery_preheat":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"BATTERY_BAG_HEAT","preOutTime":{"$map":"enabled","values":{"0":1,"1":0}}}}],"charge_limit":[{"fields":{"soc":{"type":"integer","min":0,"max":100}},"required":["soc"],"command":{"code":"CHARGE_TYPE","value":2,"extCmd":[{"code":"CHARGETYPE_SOC","value":{"$ref":"soc"}}]}}],"charge_schedule":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0]},"repeat":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"soc":{"type":"integer","min":0,"max":100}},"required":["enabled","repeat","soc"],"command":{"code":"CHARGE_TYPE","value":2,"extCmd":[{"code":"CHARGETYPE_SOC","value":{"$ref":"soc"}},{"code":"CHARGE_CYCLE","value":{"$map":"repeat","values":{"0":1,"1":2}}}]},"match":{"enabled":0}},{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[1]},"repeat":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"start_minute":{"type":"integer","min":0,"max":1439},"duration_minutes":{"type":"integer","min":1,"max":1440}},"required":["enabled","repeat","start_minute","duration_minutes"],"command":{"code":"CHARGE_TYPE","value":1,"extCmd":[{"code":"CHARGE_START","value":{"$clock":["start_minute"]}},{"code":"CHARGE_END","value":{"$clock":["start_minute","duration_minutes"]}},{"code":"CHARGE_CYCLE","value":{"$map":"repeat","values":{"0":1,"1":2}}}]},"match":{"enabled":1}}],"travel_schedule":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0]},"task_id":{"type":"integer","min":0,"max":2147483647},"start_minute":{"type":"integer","min":0,"max":1439},"cycle":{"type":"cycle"}},"required":["enabled"],"command":{"code":"RESERVATION_TRAVEL_CONTROL","value":"","extCmd":[{"code":"TRAVEL_SWITCH","value":{"$map":"enabled","values":{"0":2,"1":1}}},{"code":"TASK_ID_AIR","value":{"$ref":"task_id"},"$optional":"task_id"},{"code":"HOUR_TIME","value":{"$hour":"start_minute"},"$optional":"start_minute"},{"code":"MINUTE_TIME","value":{"$minute":"start_minute"},"$optional":"start_minute"},{"code":"REPEAT_TYPE","value":{"$ref":"cycle"},"$optional":"cycle"}]},"match":{"enabled":0}},{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[1]},"task_id":{"type":"integer","min":0,"max":2147483647},"start_minute":{"type":"integer","min":0,"max":1439},"cycle":{"type":"cycle"}},"required":["enabled","start_minute","cycle"],"command":{"code":"RESERVATION_TRAVEL_CONTROL","value":"","extCmd":[{"code":"TRAVEL_SWITCH","value":{"$map":"enabled","values":{"0":2,"1":1}}},{"code":"TASK_ID_AIR","value":{"$ref":"task_id"},"$optional":"task_id"},{"code":"HOUR_TIME","value":{"$hour":"start_minute"},"$optional":"start_minute"},{"code":"MINUTE_TIME","value":{"$minute":"start_minute"},"$optional":"start_minute"},{"code":"REPEAT_TYPE","value":{"$ref":"cycle"},"$optional":"cycle"}]},"match":{"enabled":1}}],"welcome_light":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0]}},"required":["enabled"],"command":{"code":"LIGHT_SHOW_MODEL","value":3},"match":{"enabled":0}},{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[1]},"mode":{"type":"integer","min":0,"max":2147483647,"enum":[1,2,3]}},"required":["enabled","mode"],"command":{"code":"LIGHT_SHOW_MODEL","value":{"$map":"mode","values":{"1":0,"2":1,"3":2}}},"match":{"enabled":1}}],"low_beam":[{"fields":{"enabled":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["enabled"],"command":{"code":"Light","extCmd":[{"code":"DippedHlight","value":{"$map":"enabled","values":{"0":1,"1":2}}}]}}],"vehicle_inspection":[{"fields":{},"required":[],"command":{"code":"EXAM_CHECKUP"}}],"cab_overheat":[{"fields":{"switch_state":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"temperature":{"type":"string","pattern":"-?[0-9]+(?:\\.[0-9]+)?"}},"required":["switch_state"],"command":{"code":"CAB_OVERHEAT_PROTECTION_MODE","value":{"$ref":"switch_state"},"extCmd":[{"code":"OVERHEAT_PROTECTION_TEMPERATURE","value":{"$ref":"temperature"},"$optional":"temperature"}]}}],"remote_start":[{"fields":{},"required":[],"command":{"code":"REMOTE_START_UP","value":0}}],"power_doors":[{"fields":{"left_front":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"right_front":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"left_rear":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]},"right_rear":{"type":"integer","min":0,"max":2147483647,"enum":[0,1]}},"required":["left_front","right_front","left_rear","right_rear"],"command":{"code":"REMOTE_CONTROL_DOOR","value":"","extCmd":[{"code":"LEFT_FRONT_DOOR","value":{"$ref":"left_front"}},{"code":"RIGHT_FRONT_DOOR","value":{"$ref":"right_front"}},{"code":"LEFT_AFTER_DOOR","value":{"$ref":"left_rear"}},{"code":"RIGHT_AFTER_DOOR","value":{"$ref":"right_rear"}}]}}],"scene_control":[{"fields":{"requests_json":{"type":"scene_requests"},"changes_json":{"type":"scene_changes"}},"required":["requests_json","changes_json"],"command":{"code":"SCENE_INSTRUCT_CONTROL_V2","value":"","extCmd":[{"code":"SCENE_PARAM_LIST_V2","value":{"$ref":"requests_json"}},{"code":"SCENE_CHANGE_LIST_V2","value":{"$ref":"changes_json"}}]}}]},"unsupported":{"air_schedule":"No independent AirAppointmentControl STSP mapper in inspected baseline; travel_schedule is a separate operation.","external_discharge":"No verified discharge command; ELECTRIC_OUTER_PORT is ChargingFlapControl, not external discharge.","sunroof_position":"Inspected STSP mapper discards percent.","sunshade":"No separate verified STSP shade mapping.","rear_seat_ventilation":"No emitted rear ventilation extCmd in baseline.","third_row_seats":"No emitted third row mappings.","run_duration":"No verified STSP duration mapping; no automatic stop promise."}}`

func stspFeatureCatalog() map[string]any {
	var v map[string]any
	_ = json.Unmarshal([]byte(stspFeaturesJSON), &v)
	return v
}
func STSPFeatureCatalog() map[string]any { return stspFeatureCatalog() }
func stspFeatureInt(v any) (int, error) {
	switch v.(type) {
	case int, int64, float64, json.Number:
	default:
		return 0, fmt.Errorf("invalid STSP integer")
	}
	n, e := strconv.ParseFloat(text(v), 64)
	if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n || n < -2147483648 || n > 2147483647 {
		return 0, fmt.Errorf("invalid STSP integer")
	}
	return int(n), nil
}
func stspFeatureValidate(v any, f map[string]any) error {
	kind := text(f["type"])
	if kind == "integer" {
		n, e := stspFeatureInt(v)
		if e != nil {
			return e
		}
		if float64(n) < f["min"].(float64) || float64(n) > f["max"].(float64) {
			return fmt.Errorf("integer out of range")
		}
		if values, ok := f["enum"].([]any); ok {
			found := false
			for _, value := range values {
				if float64(n) == value {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("invalid enum")
			}
		}
		return nil
	}
	s, ok := v.(string)
	if !ok || len(s) == 0 || len(s) > 65536 {
		return fmt.Errorf("invalid STSP string")
	}
	if pattern, ok := f["pattern"].(string); ok && !regexp.MustCompile(`\A(?:`+pattern+`)\z`).MatchString(s) {
		return fmt.Errorf("invalid string format")
	}
	if kind == "cycle" {
		if !regexp.MustCompile(`^(0|[1-7](-[1-7])*)$`).MatchString(s) {
			return fmt.Errorf("invalid cycle")
		}
		seen := map[string]bool{}
		for _, x := range strings.Split(s, "-") {
			if seen[x] {
				return fmt.Errorf("duplicate cycle")
			}
			seen[x] = true
		}
	}
	if strings.HasPrefix(kind, "scene_") {
		var raw any
		if json.Unmarshal([]byte(s), &raw) != nil {
			return fmt.Errorf("invalid scene JSON")
		}
		rows, ok := raw.([]any)
		if !ok || len(rows) > 32 {
			return fmt.Errorf("invalid scene array")
		}
		for _, item := range rows {
			row, ok := item.(map[string]any)
			if !ok || len(row) != 2 {
				return fmt.Errorf("invalid scene fields")
			}
			for k, value := range row {
				if kind == "scene_requests" {
					if k != "type" && k != "value" {
						return fmt.Errorf("invalid scene field")
					}
					if _, e := stspFeatureInt(value); e != nil {
						return e
					}
				} else {
					if k != "serialNo" && k != "changeStatus" {
						return fmt.Errorf("invalid scene field")
					}
					s, ok := value.(string)
					if !ok || len(s) == 0 || len(s) > 128 {
						return fmt.Errorf("invalid scene string")
					}
				}
			}
		}
	}
	return nil
}

// STSPFeatureCommand builds a reviewed command without network access.
func STSPFeatureCommand(feature string, p map[string]any) (map[string]any, error) {
	cases, ok := stspFeatureCatalog()["features"].(map[string]any)[feature].([]any)
	if !ok {
		return nil, fmt.Errorf("unsupported STSP feature")
	}
	var spec map[string]any
	for _, c := range cases {
		candidate := c.(map[string]any)
		match := true
		if m, ok := candidate["match"].(map[string]any); ok {
			for k, v := range m {
				n, e := stspFeatureInt(p[k])
				if e != nil || float64(n) != v {
					match = false
				}
			}
		}
		if match {
			spec = candidate
			break
		}
	}
	if spec == nil {
		return nil, fmt.Errorf("invalid feature parameters")
	}
	fields := spec["fields"].(map[string]any)
	for _, v := range spec["required"].([]any) {
		if _, ok := p[v.(string)]; !ok {
			return nil, fmt.Errorf("missing field")
		}
	}
	for k, v := range p {
		f, ok := fields[k].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("unsupported parameter")
		}
		if e := stspFeatureValidate(v, f); e != nil {
			return nil, e
		}
	}
	if feature == "scene_control" {
		var a, b []any
		json.Unmarshal([]byte(p["requests_json"].(string)), &a)
		json.Unmarshal([]byte(p["changes_json"].(string)), &b)
		if len(a)+len(b) == 0 {
			return nil, fmt.Errorf("empty scene intent")
		}
	}
	var render func(any) any
	render = func(node any) any {
		switch n := node.(type) {
		case []any:
			out := []any{}
			for _, v := range n {
				if d, ok := v.(map[string]any); ok {
					if key, ok := d["$optional"].(string); ok {
						if _, ok := p[key]; !ok {
							continue
						}
					}
				}
				out = append(out, render(v))
			}
			return out
		case map[string]any:
			if k, ok := n["$ref"].(string); ok {
				return p[k]
			}
			if k, ok := n["$map"].(string); ok {
				value, _ := stspFeatureInt(p[k])
				return n["values"].(map[string]any)[strconv.Itoa(value)]
			}
			if keys, ok := n["$clock"].([]any); ok {
				minute := 0
				for _, k := range keys {
					v, _ := stspFeatureInt(p[k.(string)])
					minute += v
				}
				minute %= 1440
				return fmt.Sprintf("000000%02d%02d00", minute/60, minute%60)
			}
			if k, ok := n["$hour"].(string); ok {
				v, _ := stspFeatureInt(p[k])
				return v / 60
			}
			if k, ok := n["$minute"].(string); ok {
				v, _ := stspFeatureInt(p[k])
				return v % 60
			}
			out := map[string]any{}
			for k, v := range n {
				if k != "$optional" {
					out[k] = render(v)
				}
			}
			return out
		default:
			return node
		}
	}
	return render(spec["command"]).(map[string]any), nil
}
func (c *Client) SubmitSTSPFeature(ctx context.Context, vin, feature string, params map[string]any, modelCode, pcode string) (Ticket, error) {
	command, e := STSPFeatureCommand(feature, params)
	if e != nil {
		return Ticket{}, e
	}
	return c.SubmitSTSPExperimental(ctx, vin, command, modelCode, pcode)
}
