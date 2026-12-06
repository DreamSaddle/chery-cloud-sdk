package cherysdk

import (
	"encoding/json"
	"regexp"
	"strings"
)

var cheryFeatureSpecJSON = `{"sunroof":{"remote":["209"],"stsp_remote":["00714"],"ble":["1130"],"remote_actions":{"open":"20901","vent":"20902","close":"20903"},"ble_actions":{"open":"113001","vent":"113002","close":"113003"},"sdk_platforms":["0","2"]},"electric_tailgate":{"remote":["207"],"stsp_remote":["00717"],"ble":["1127"],"remote_actions":{"open":"20701","close":"20702"},"ble_actions":{},"sdk_platforms":["0","1","2"]},"trunk_unlock":{"remote":["20502"],"stsp_remote":[],"ble":["100902"],"remote_actions":{},"ble_actions":{},"sdk_platforms":[]}}`

func cfCode(v any) *string {
	if s, ok := v.(string); ok {
		if !regexp.MustCompile(`^[0-9]+$`).MatchString(s) {
			return nil
		}
		return &s
	}
	return capabilityCode(v)
}
func cfPresence(v any) any {
	s, ok := v.(string)
	if !ok || len(s) > 256 {
		return nil
	}
	for _, c := range s {
		if c < 32 || c == 127 {
			return nil
		}
	}
	return strings.TrimSpace(s) != "" && strings.TrimSpace(s) != "0"
}
func cfOr(a, b any) any {
	if a == true || b == true {
		return true
	}
	if a == false && b == false {
		return false
	}
	return nil
}
func cfValue(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}
func cfStrings(v any) []string {
	out := []string{}
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// CheryFeatures separates remote permission evidence, BLE evidence and physical equipment. No HTTP.
func CheryFeatures(vehicle map[string]any, permissions any) map[string]any {
	var spec map[string]map[string]any
	if json.Unmarshal([]byte(cheryFeatureSpecJSON), &spec) != nil {
		panic("invalid built-in feature spec")
	}
	platform := cfValue(cfCode(vehicle["platform"]))
	if platform != "0" && platform != "1" && platform != "2" {
		platform = nil
	}
	stsp := platform == "2"
	normalized, _ := json.Marshal(permissions)
	var raw any
	_ = json.Unmarshal(normalized, &raw)
	var rows []any
	if stsp {
		if obj, ok := raw.(map[string]any); ok {
			rows, _ = obj["funs"].([]any)
		}
	} else {
		rows, _ = raw.([]any)
	}
	valid := platform != nil && len(rows) > 0 && len(rows) <= 4096
	ids := map[string]bool{}
	if valid {
		for _, x := range rows {
			obj, ok := x.(map[string]any)
			var c *string
			if ok {
				if stsp {
					if s, ok := obj["cmdCode"].(string); ok && regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(s) {
						c = &s
					}
				} else {
					c = cfCode(obj["id"])
				}
			}
			if c == nil || ids[*c] {
				valid = false
				break
			}
			ids[*c] = true
		}
	}
	listed := func(codes []string, available bool) any {
		if !valid || !available || len(codes) == 0 {
			return nil
		}
		for _, c := range codes {
			if ids[c] {
				return true
			}
		}
		return false
	}
	features := map[string]any{}
	for name, s := range spec {
		rc := cfStrings(s["remote"])
		bc := cfStrings(s["ble"])
		if stsp {
			rc = cfStrings(s["stsp_remote"])
			bc = []string{}
		}
		remote, ble := listed(rc, true), listed(bc, !stsp)
		ra, ba := map[string]any{}, map[string]any{}
		for k, v := range s["remote_actions"].(map[string]any) {
			ra[k] = listed([]string{v.(string)}, !stsp)
		}
		for k, v := range s["ble_actions"].(map[string]any) {
			ba[k] = listed([]string{v.(string)}, !stsp)
		}
		var supported any
		if platform != nil {
			supported = false
			for _, p := range cfStrings(s["sdk_platforms"]) {
				if p == platform {
					supported = true
				}
			}
		}
		features[name] = map[string]any{"remote_permission_codes": rc, "ble_permission_codes": bc, "remote_listed": remote, "ble_listed": ble, "any_channel_listed": cfOr(remote, ble), "remote_actions": ra, "ble_actions": ba, "remote_sdk_supported": supported, "ble_sdk_supported": false, "hardware": nil, "executable": nil}
	}
	kind := cfValue(cfCode(vehicle["sunroofType"]))
	dk := cfValue(cfCode(vehicle["dkType"]))
	address := cfPresence(vehicle["bleMac"])
	var configured any
	if dk != nil {
		configured = dk != "0"
	}
	version := cfValue(cfCode(vehicle["dkVersion"]))
	k := "unknown"
	if kind == "0" {
		k = "electric"
	} else if kind == "1" {
		k = "panoramic"
	}
	source := "unknown"
	if valid {
		source = "id_list"
		if stsp {
			source = "stsp_funs"
		}
	}
	return map[string]any{"schema_version": 1, "platform": platform, "permission_source": source, "permissions_valid": valid, "features": features, "vehicle_configuration": map[string]any{"sunroof_type": kind, "sunroof_kind": k, "bluetooth_key": map[string]any{"dk_type": dk, "dk_version": version, "address_present": address, "host_present": cfPresence(vehicle["hostName"]), "configuration_present": cfOr(configured, address), "hardware": nil, "account_authorized": nil, "device_registered": nil, "key_active": nil, "protocol_lookup_ready": false}}}
}
