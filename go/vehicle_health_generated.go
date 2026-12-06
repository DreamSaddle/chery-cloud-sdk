package cherysdk

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const vehicleHealthSpec = `{"protocols":["ntsp","dtsp","stsp","zhiyun0300","qq"],"battery_mapping_keys":["voltage_field","voltage_unit","soc_field","warning_field","warning_active","warning_normal"],"wheels":[{"position":"front_left","pressure":"lFrontTyre","kpa":"leftFrontTyrekPa","temperature":"lFrontTyreTemp","alarm":"lFrontTyreCall","low_alarm":"lFrontTyreLowCall","stsp_pressure":"lfbfPsi","stsp_temperature":"leftFrontTireTemperature"},{"position":"front_right","pressure":"rFrontTyre","kpa":"rightFrontTyrekPa","temperature":"rFrontTyreTemp","alarm":"rFrontTyreCall","low_alarm":"rFrontTyreLowCall","stsp_pressure":"rhbfPsi","stsp_temperature":"rightFrontTireTemperature"},{"position":"rear_left","pressure":"lRearTyre","kpa":"leftRearTyrekPa","temperature":"lRearTyreTemp","alarm":"lRearTyreCall","low_alarm":"lBackTyreLowCall","stsp_pressure":"lfatPsi","stsp_temperature":"leftBackTireTemperature"},{"position":"rear_right","pressure":"rRearTyre","kpa":"rightRearTyrekPa","temperature":"rRearTyreTemp","alarm":"rRearTyreCall","low_alarm":"rBackTyreLowCall","stsp_pressure":"rhatPsi","stsp_temperature":"rightBackTireTemperature"}],"alarms":{"0":{"name":"normal","conditions":[]},"1":{"name":"rapid_loss","conditions":["rapid_loss"]},"2":{"name":"low_pressure","conditions":["low_pressure"]},"3":{"name":"high_pressure","conditions":["high_pressure"]},"4":{"name":"high_temp","conditions":["high_temperature"]},"5":{"name":"sensor_fault","conditions":["sensor_fault"]},"6":{"name":"high_pressure_high_temp","conditions":["high_pressure","high_temperature"]},"7":{"name":"low_pressure_high_temp","conditions":["low_pressure","high_temperature"]},"8":{"name":"high_temp_sensor_fault","conditions":["high_temperature","sensor_fault"]},"9":{"name":"low_pressure_sensor_fault","conditions":["low_pressure","sensor_fault"]},"10":{"name":"low_pressure_high_temp_sensor_fault","conditions":["low_pressure","high_temperature","sensor_fault"]},"11":{"name":"high_pressure_sensor_fault","conditions":["high_pressure","sensor_fault"]},"12":{"name":"high_pressure_high_temp_2","conditions":["high_pressure","high_temperature"]},"13":{"name":"rapid_loss_sensor_fault","conditions":["rapid_loss","sensor_fault"]},"14":{"name":"rapid_loss_high_temp","conditions":["rapid_loss","high_temperature"]},"15":{"name":"rapid_loss_high_temp_sensor_fault","conditions":["rapid_loss","high_temperature","sensor_fault"]}},"protocol_alarms":{"ntsp":{"0":{"name":"normal","conditions":[]},"1":{"name":"rapid_loss","conditions":["rapid_loss"]},"2":{"name":"low_pressure","conditions":["low_pressure"]},"3":{"name":"high_pressure","conditions":["high_pressure"]},"4":{"name":"high_temp","conditions":["high_temperature"]},"5":{"name":"sensor_fault","conditions":["sensor_fault"]},"6":{"name":"high_pressure_high_temp","conditions":["high_pressure","high_temperature"]},"7":{"name":"low_pressure_high_temp","conditions":["low_pressure","high_temperature"]},"8":{"name":"high_temp_sensor_fault","conditions":["high_temperature","sensor_fault"]},"9":{"name":"low_pressure_sensor_fault","conditions":["low_pressure","sensor_fault"]},"10":{"name":"low_pressure_high_temp_sensor_fault","conditions":["low_pressure","high_temperature","sensor_fault"]},"11":{"name":"high_pressure_sensor_fault","conditions":["high_pressure","sensor_fault"]},"12":{"name":"high_pressure_high_temp_2","conditions":["high_pressure","high_temperature"]},"13":{"name":"rapid_loss_sensor_fault","conditions":["rapid_loss","sensor_fault"]},"14":{"name":"rapid_loss_high_temp","conditions":["rapid_loss","high_temperature"]},"15":{"name":"rapid_loss_high_temp_sensor_fault","conditions":["rapid_loss","high_temperature","sensor_fault"]}},"dtsp":{"0":{"name":"normal","conditions":[]},"1":{"name":"rapid_loss","conditions":["rapid_loss"]},"2":{"name":"low_pressure","conditions":["low_pressure"]},"3":{"name":"high_pressure","conditions":["high_pressure"]},"4":{"name":"high_temp","conditions":["high_temperature"]},"5":{"name":"sensor_fault","conditions":["sensor_fault"]},"6":{"name":"high_pressure_high_temp","conditions":["high_pressure","high_temperature"]},"7":{"name":"low_pressure_high_temp","conditions":["low_pressure","high_temperature"]},"8":{"name":"high_temp_sensor_fault","conditions":["high_temperature","sensor_fault"]},"9":{"name":"low_pressure_sensor_fault","conditions":["low_pressure","sensor_fault"]},"10":{"name":"low_pressure_high_temp_sensor_fault","conditions":["low_pressure","high_temperature","sensor_fault"]},"11":{"name":"high_pressure_sensor_fault","conditions":["high_pressure","sensor_fault"]},"12":{"name":"high_pressure_high_temp_2","conditions":["high_pressure","high_temperature"]},"13":{"name":"rapid_loss_sensor_fault","conditions":["rapid_loss","sensor_fault"]},"14":{"name":"rapid_loss_high_temp","conditions":["rapid_loss","high_temperature"]},"15":{"name":"rapid_loss_high_temp_sensor_fault","conditions":["rapid_loss","high_temperature","sensor_fault"]}},"zhiyun0300":{"0":{"name":"normal","conditions":[]},"1":{"name":"abnormal","conditions":["abnormal"]},"2":{"name":"abnormal","conditions":["abnormal"]},"3":{"name":"abnormal","conditions":["abnormal"]},"4":{"name":"abnormal","conditions":["abnormal"]},"5":{"name":"abnormal","conditions":["abnormal"]}},"stsp":{},"qq":{}},"low_alarm_protocols":["ntsp","dtsp"]}`

func healthNumber(v any, min, max float64) *float64 {
	var s string
	isString := false
	switch n := v.(type) {
	case string:
		s = strings.TrimSpace(n)
		isString = true
	case int, int64, float64, json.Number:
		s = fmt.Sprint(n)
	default:
		return nil
	}
	if isString && !energyDecimal.MatchString(s) {
		return nil
	}
	n, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < min || n > max {
		return nil
	}
	return &n
}
func healthCode(v any) *string {
	n := healthNumber(v, 0, 255)
	if n == nil || math.Trunc(*n) != *n {
		return nil
	}
	s := strconv.Itoa(int(*n))
	return &s
}
func healthN(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
func healthS(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}
func healthStatus(v *bool) string {
	if v == nil {
		return "unknown"
	}
	if *v {
		return "warning"
	}
	return "normal"
}

// NormalizeVehicleHealth is pure; a low-voltage mapping must be explicitly supplied from verified metadata.
func NormalizeVehicleHealth(raw map[string]any, protocol string, m map[string]string) (map[string]any, error) {
	if raw == nil {
		return nil, fmt.Errorf("raw state required")
	}
	var spec map[string]any
	_ = json.Unmarshal([]byte(vehicleHealthSpec), &spec)
	valid := false
	for _, v := range spec["protocols"].([]any) {
		if v == protocol {
			valid = true
		}
	}
	if !valid {
		return nil, fmt.Errorf("unsupported health protocol")
	}
	keys := map[string]bool{}
	for _, v := range spec["battery_mapping_keys"].([]any) {
		keys[v.(string)] = true
	}
	for k, v := range m {
		if !keys[k] || len(v) == 0 || len(v) > 128 || (strings.HasSuffix(k, "_field") && !regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`).MatchString(v)) {
			return nil, fmt.Errorf("invalid battery mapping")
		}
	}
	_, vf := m["voltage_field"]
	_, vu := m["voltage_unit"]
	if vf != vu || (vu && m["voltage_unit"] != "V" && m["voltage_unit"] != "mV") {
		return nil, fmt.Errorf("choose explicit voltage unit")
	}
	wc := 0
	for _, k := range []string{"warning_field", "warning_active", "warning_normal"} {
		if _, ok := m[k]; ok {
			wc++
		}
	}
	if wc != 0 && (wc != 3 || m["warning_active"] == m["warning_normal"]) {
		return nil, fmt.Errorf("choose distinct warning values")
	}
	tyres := []any{}
	flags := []*bool{}
	alarms := spec["protocol_alarms"].(map[string]any)[protocol].(map[string]any)
	for _, item := range spec["wheels"].([]any) {
		w := item.(map[string]any)
		stsp := protocol == "stsp"
		source := ""
		var pressure *float64
		if stsp {
			source = w["stsp_pressure"].(string)
			pressure = healthNumber(raw[source], 0, 10)
			if pressure != nil {
				*pressure *= 100
			}
		} else if _, ok := raw[w["kpa"].(string)]; ok {
			source = w["kpa"].(string)
			pressure = healthNumber(raw[source], 0, 1000)
		} else {
			source = w["pressure"].(string)
			unit := "bar"
			if v, ok := raw["tyreUnit"]; ok {
				unit = ""
				if s, ok := v.(string); ok {
					unit = strings.ToLower(strings.TrimSpace(s))
				}
			}
			if scale, ok := map[string]float64{"bar": 100, "kpa": 1, "psi": 6.894757293168}[unit]; ok {
				pressure = healthNumber(raw[source], 0, 1000/scale)
				if pressure != nil {
					*pressure *= scale
				}
			}
		}
		temp := w["temperature"].(string)
		if stsp {
			temp = w["stsp_temperature"].(string)
		}
		var as, ls *string
		if !stsp {
			a := w["alarm"].(string)
			l := w["low_alarm"].(string)
			as = &a
			ls = &l
		}
		var ar, lr any
		if as != nil {
			ar = raw[*as]
		}
		if ls != nil {
			lr = raw[*ls]
		}
		code := healthCode(ar)
		var entry map[string]any
		if code != nil {
			entry, _ = alarms[*code].(map[string]any)
		}
		conditions := []any{}
		if entry != nil {
			conditions = append(conditions, entry["conditions"].([]any)...)
		}
		var low *string
		if protocol == "ntsp" || protocol == "dtsp" {
			low = healthCode(lr)
		}
		var lw *bool
		extra := ""
		if low != nil {
			switch *low {
			case "0":
				lw = capabilityBool(false)
			case "1":
				lw = capabilityBool(true)
				extra = "abnormal"
			case "2":
				lw = capabilityBool(true)
				extra = "low_pressure"
			}
		}
		if extra != "" {
			found := false
			for _, v := range conditions {
				if v == extra {
					found = true
				}
			}
			if !found {
				conditions = append(conditions, extra)
			}
		}
		var warning *bool
		if (entry != nil && *code != "0") || (lw != nil && *lw) {
			warning = capabilityBool(true)
		} else if entry != nil && *code == "0" {
			warning = capabilityBool(false)
		}
		flags = append(flags, warning)
		name := "unknown"
		if entry != nil {
			name = entry["name"].(string)
		}
		tyres = append(tyres, map[string]any{"position": w["position"], "pressure_kpa": healthN(pressure), "temperature_c": healthN(healthNumber(raw[temp], -60, 150)), "pressure_source": source, "temperature_source": temp, "alarm_source": healthS(as), "alarm_raw": ar, "alarm_code": healthS(code), "alarm_name": name, "conditions": conditions, "warning": capabilityBoolValue(warning), "low_alarm_source": healthS(ls), "low_alarm_raw": lr, "low_pressure_warning": capabilityBoolValue(lw), "status": healthStatus(warning)})
	}
	max := 32.0
	if m["voltage_unit"] == "mV" {
		max = 32000
	}
	var vv, sv, wv any
	if key, ok := m["voltage_field"]; ok {
		vv = raw[key]
	}
	if key, ok := m["soc_field"]; ok {
		sv = raw[key]
	}
	if key, ok := m["warning_field"]; ok {
		wv = raw[key]
	}
	voltage := healthNumber(vv, 0, max)
	if voltage != nil && m["voltage_unit"] == "mV" {
		*voltage /= 1000
	}
	soc := healthNumber(sv, 0, 100)
	var token *string
	if v, ok := wv.(string); ok {
		s := strings.TrimSpace(v)
		token = &s
	} else if n := healthNumber(wv, -9007199254740991, 9007199254740991); n != nil && math.Trunc(*n) == *n {
		s := fmt.Sprintf("%.0f", *n)
		token = &s
	}
	var bw *bool
	if token != nil {
		if *token == m["warning_active"] {
			bw = capabilityBool(true)
		} else if *token == m["warning_normal"] {
			bw = capabilityBool(false)
		}
	}
	fields := map[string]any{}
	for k, v := range m {
		fields[k] = v
	}
	reason := "unmapped"
	if len(m) > 0 {
		reason = "explicit_mapping"
	}
	var all *bool
	complete := true
	for _, f := range flags {
		if f != nil && *f {
			all = capabilityBool(true)
		}
		if f == nil {
			complete = false
		}
	}
	if all == nil && complete {
		all = capabilityBool(false)
	}
	return map[string]any{"schema_version": 1, "protocol": protocol, "tyres": tyres, "tyre_warning": capabilityBoolValue(all), "low_voltage_battery": map[string]any{"mapping_configured": len(m) > 0, "voltage_v": healthN(voltage), "soc_percent": healthN(soc), "low_voltage_warning": capabilityBoolValue(bw), "status": healthStatus(bw), "source_fields": fields, "reason": reason}}, nil
}
