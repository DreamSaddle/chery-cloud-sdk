package cherysdk

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var capabilityDigits = regexp.MustCompile(`^[0-9]+$`)

// capabilityCode preserves numeric identifier strings, including leading zeroes.
func capabilityCode(value any) *string {
	var s string
	switch v := value.(type) {
	case string:
		s = strings.TrimSpace(v)
		if !capabilityDigits.MatchString(s) {
			return nil
		}
		return &s
	case int:
		s = strconv.FormatInt(int64(v), 10)
	case int8:
		s = strconv.FormatInt(int64(v), 10)
	case int16:
		s = strconv.FormatInt(int64(v), 10)
	case int32:
		s = strconv.FormatInt(int64(v), 10)
	case int64:
		s = strconv.FormatInt(v, 10)
	case uint:
		s = strconv.FormatUint(uint64(v), 10)
	case uint8:
		s = strconv.FormatUint(uint64(v), 10)
	case uint16:
		s = strconv.FormatUint(uint64(v), 10)
	case uint32:
		s = strconv.FormatUint(uint64(v), 10)
	case uint64:
		s = strconv.FormatUint(v, 10)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 9007199254740991 || math.Trunc(v) != v {
			return nil
		}
		if v == 0 {
			v = 0
		}
		s = strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 9007199254740991 || math.Trunc(f) != f {
			return nil
		}
		if f == 0 {
			f = 0
		}
		s = strconv.FormatFloat(f, 'f', -1, 64)
	case json.Number:
		f, e := v.Float64()
		if e != nil {
			return nil
		}
		return capabilityCode(f)
	default:
		return nil
	}
	if !capabilityDigits.MatchString(s) || len(s) > 16 || (len(s) == 16 && s > "9007199254740991") {
		return nil
	}
	return &s
}
func capabilityBool(v bool) *bool { return &v }
func capabilityBoolValue(v *bool) any {
	if v == nil {
		return nil
	}
	return *v
}
func capabilityList(v any) ([]any, bool) {
	switch rows := v.(type) {
	case []any:
		return rows, true
	case []map[string]any:
		out := make([]any, len(rows))
		for i, row := range rows {
			out[i] = row
		}
		return out, true
	default:
		return nil, false
	}
}

// ZhiyunPermission evaluates an explicitly requested permission path. Unknown or
// incompatible trees return nil. A parent denied with state 0 denies its branch.
func ZhiyunPermission(body map[string]any, path []string) (*bool, error) {
	if len(path) < 1 || len(path) > 8 {
		return nil, zyError("invalid_input")
	}
	ids := make([]string, len(path))
	for i, p := range path {
		id := strings.TrimSpace(p)
		if id == "" {
			return nil, zyError("invalid_input")
		}
		ids[i] = id
	}
	root := zyObject(body["authoriy"])
	if root == nil {
		return nil, nil
	}
	children, ok := capabilityList(root["children"])
	if !ok {
		return nil, nil
	}
	for index, id := range ids {
		var match map[string]any
		count := 0
		for _, child := range children {
			node := zyObject(child)
			if node == nil {
				continue
			}
			nodeID := capabilityCode(node["id"])
			if nodeID != nil && *nodeID == id {
				match = node
				count++
			}
		}
		if count != 1 {
			return nil, nil
		}
		state := capabilityCode(match["state"])
		if state == nil {
			return nil, nil
		}
		if *state == "0" {
			return capabilityBool(false), nil
		}
		if *state != "1" {
			return nil, nil
		}
		if index == len(ids)-1 {
			return capabilityBool(true), nil
		}
		children, ok = capabilityList(match["children"])
		if !ok {
			return nil, nil
		}
	}
	return nil, nil
}

// CheryPermissionListed tests membership only. It does not identify installed hardware.
func CheryPermissionListed(body any, id string) (*bool, error) {
	target := capabilityCode(id)
	if target == nil {
		return nil, zyError("invalid_input")
	}
	rows, ok := capabilityList(body)
	if !ok || len(rows) == 0 {
		return nil, nil
	}
	count := 0
	valid := true
	for _, row := range rows {
		entry := zyObject(row)
		if entry == nil {
			valid = false
			continue
		}
		entryID := capabilityCode(entry["id"])
		if entryID == nil {
			valid = false
			continue
		}
		if *entryID == *target {
			count++
		}
	}
	if count == 1 {
		return capabilityBool(true), nil
	}
	if count > 1 || !valid {
		return nil, nil
	}
	return capabilityBool(false), nil
}

// VehicleProfile separates reported authorization from physical equipment. Chery
// powerType=1 is deliberately unknown until that enum has independent evidence.
func VehicleProfile(vehicle map[string]any, protocol string, permissions any) (map[string]any, error) {
	if protocol != "chery" && protocol != "zhiyun0300" {
		return nil, zyError("invalid_input")
	}
	field := "powerType"
	types := map[string]string{"2": "hybrid", "3": "fuel"}
	if protocol == "zhiyun0300" {
		field = "engineType"
		types["1"] = "electric"
	}
	code := capabilityCode(vehicle[field])
	kind := "unknown"
	var rawCode any
	if code != nil {
		rawCode = *code
		if known := types[*code]; known != "" {
			kind = known
		}
	}
	var supports any
	if b, ok := vehicle["supportControl"].(bool); ok {
		supports = b
	}
	var trunk, listed, open, close *bool
	var trip, tripManagement, tripSettings *bool
	if protocol == "zhiyun0300" {
		body := zyObject(permissions)
		trunk, _ = ZhiyunPermission(body, []string{"2", "205", "20502"})
		listed, _ = ZhiyunPermission(body, []string{"2", "207"})
		open, _ = ZhiyunPermission(body, []string{"2", "207", "20701"})
		close, _ = ZhiyunPermission(body, []string{"2", "207", "20702"})
	} else if p := capabilityCode(vehicle["platform"]); p != nil && *p == "2" {
		if value, ok := STSPControls(permissions)["controls"].(map[string]any)["tailgate"].(map[string]any)["service_listed"].(bool); ok {
			listed = capabilityBool(value)
		}
	} else {
		a, _ := CheryPermissionListed(permissions, "207")
		b, _ := CheryPermissionListed(permissions, "00717")
		if (a != nil && *a) || (b != nil && *b) {
			listed = capabilityBool(true)
		} else if a != nil && b != nil {
			listed = capabilityBool(false)
		}
		platform := capabilityCode(vehicle["platform"])
		legacy := (platform != nil && *platform == "0") || (a != nil && *a)
		leaf := func(id string) *bool {
			value, _ := CheryPermissionListed(permissions, id)
			if value != nil && (*value || legacy) {
				return value
			}
			return nil
		}
		trunk, open, close = leaf("20502"), leaf("20701"), leaf("20702")
		trip, tripManagement, tripSettings = leaf("105"), leaf("40301"), leaf("40704")
	}
	return map[string]any{"schema_version": 1, "protocol": protocol, "powertrain": kind, "powertrain_field": field, "powertrain_code": rawCode, "supports_remote_control": supports, "trunk_unlock_authorized": capabilityBoolValue(trunk), "electric_tailgate_control_listed": capabilityBoolValue(listed), "electric_tailgate_open_authorized": capabilityBoolValue(open), "electric_tailgate_close_authorized": capabilityBoolValue(close), "electric_tailgate_hardware": nil, "trip_view_authorized": capabilityBoolValue(trip), "trip_management_authorized": capabilityBoolValue(tripManagement), "trip_settings_authorized": capabilityBoolValue(tripSettings)}, nil
}

// Permissions performs the original App's 972 read, despite its net969 method name.
// The optional Bluetooth metadata is taken only from the uniquely matched vehicle.
func (c *ZhiyunClient) Permissions(ctx context.Context, vin string) (map[string]any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.TrimSpace(vin) == "" {
		return nil, zyError("invalid_input")
	}
	cars, e := c.vehicles(ctx)
	if e != nil {
		return nil, e
	}
	var car map[string]any
	count := 0
	for _, candidate := range cars {
		if candidate["vin"] == vin {
			car = candidate
			count++
		}
	}
	if count != 1 {
		return nil, zyError("invalid_input")
	}
	data := map[string]any{"vin": vin}
	if flag := capabilityCode(car["isBluetoothAuth"]); flag != nil && (*flag == "0" || *flag == "1") {
		data["isBluetoothAuth"] = *flag
	}
	v, e := c.call(ctx, "972", data, false)
	if e != nil {
		return nil, e
	}
	body := zyObject(v["data"])
	if body == nil {
		return nil, zyError("protocol")
	}
	return body, nil
}
