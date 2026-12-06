package cherysdk

import "regexp"

// STSPControls parses getVehFuns, not account authorization or physical equipment.
func STSPControls(permissions any) map[string]any {
	mapping := map[string]string{"rapid_cool":"","rapid_heat":"","air_clean":"","high_temperature_sterilize":"","green_cabin":"","pet_mode":"","sentinel_mode":"","defense_mode":"","camping_mode":"","vehicle_power":"","phev_power":"","air_purifier":"","charging_flap":"","charging_port_lock":"00764","nap_mode":"","battery_preheat":"","charge_limit":"00784","charge_schedule":"00720","travel_schedule":"00810","welcome_light":"","low_beam":"","vehicle_inspection":"","cab_overheat":"","remote_start":"00779","power_doors":"","scene_control":"","front_defrosting": "00657", "lock": "00623", "engine": "00779", "air": "1010", "window": "00715", "tailgate": "00717", "find_car": "00625", "sunroof": "00714", "charge_start_stop_control": "00749", "steering_wheel_control": "00718", "seat": "00719"}
	ids := map[string]bool{}
	valid := false
	if body, ok := permissions.(map[string]any); ok {
		if rows, ok := body["funs"].([]any); ok && len(rows) > 0 {
			valid = true
			for _, item := range rows {
				row, ok := item.(map[string]any)
				if !ok {
					valid = false
					break
				}
				code, ok := row["cmdCode"].(string)
				if !ok || !regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(code) || ids[code] {
					valid = false
					break
				}
				ids[code] = true
			}
		}
	}
	controls := map[string]any{}
	for action, code := range mapping {
		var listed any
		var permission any
		if code != "" {
			permission = code
			if valid {
				listed = ids[code]
			}
		}
		controls[action] = map[string]any{"sdk_supported": true, "service_listed": listed, "account_authorized": nil, "hardware": nil, "executable": nil, "permission_code": permission}
	}
	return map[string]any{"schema_version": 1, "platform": "2", "controls": controls}
}
