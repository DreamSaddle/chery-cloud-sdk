package cherysdk

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type VehicleEnergy struct {
	BatteryPercent *float64 `json:"battery_percent"`
	ElectricRange  *float64 `json:"electric_range"`
}

var energyDecimal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)

func energyNumber(value any, percent bool) *float64 {
	var n float64
	switch v := value.(type) {
	case string:
		v = strings.TrimSpace(v)
		if !energyDecimal.MatchString(v) {
			return nil
		}
		var e error
		n, e = strconv.ParseFloat(v, 64)
		if e != nil {
			return nil
		}
	case json.Number:
		var e error
		n, e = v.Float64()
		if e != nil {
			return nil
		}
	case float64:
		n = v
	case float32:
		n = float64(v)
	case int:
		n = float64(v)
	case int64:
		n = float64(v)
	case int32:
		n = float64(v)
	case uint:
		n = float64(v)
	case uint64:
		n = float64(v)
	case uint32:
		n = float64(v)
	default:
		return nil
	}
	if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || (percent && n > 100) {
		return nil
	}
	return &n
}
func (s VehicleState) Energy() VehicleEnergy {
	return VehicleEnergy{energyNumber(s.Values["electricitySurplus"], true), energyNumber(s.Values["electricitymileage"], false)}
}
func energyScalar(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
