package cherysdk

import (
	"fmt"
	"strconv"
)

func seatGrade(value any, max int) (int, error) {
	var s string
	switch v := value.(type) {
	case string:
		s = v
	case int:
		s = strconv.Itoa(v)
	case int64:
		s = strconv.FormatInt(v, 10)
	default:
		return 0, fmt.Errorf("seat grade must be canonical integer")
	}
	n, e := strconv.Atoi(s)
	if e != nil || strconv.Itoa(n) != s || n < 0 || n > max {
		return 0, fmt.Errorf("seat grade is outside supported range")
	}
	return n, nil
}
func stspSeatCommand(params map[string]any) (map[string]any, error) {
	heat := map[string]string{"mSeatHeating": "LEFTHEAT", "pSeatHeating": "RIGHTHEAT", "blSeatHeating": "BACKLEFTHEAT", "bmSeatHeating": "BACKMIDDLEHEAT", "brSeatHeating": "BACKRIGHTHEAT"}
	vent := map[string]string{"mSeatAiry": "LEFTBLOW", "pSeatAiry": "RIGHTBLOW"}
	hasHeat, hasVent := false, false
	for field, value := range params {
		if _, ok := heat[field]; ok {
			hasHeat = true
		} else if _, ok := vent[field]; ok {
			hasVent = true
		} else {
			return nil, fmt.Errorf("STSP seat field or duration is unsupported")
		}
		if _, e := seatGrade(value, 3); e != nil {
			return nil, e
		}
	}
	if !hasHeat && !hasVent {
		return nil, fmt.Errorf("STSP seat requires intent")
	}
	if hasHeat && hasVent {
		return nil, fmt.Errorf("STSP heating and ventilation must be separate commands")
	}
	mapping, order, code := heat, []string{"mSeatHeating", "pSeatHeating", "blSeatHeating", "bmSeatHeating", "brSeatHeating"}, "SEAT_HEATING"
	if hasVent {
		mapping = vent
		order = []string{"mSeatAiry", "pSeatAiry"}
		code = "SEAT_VEN"
	}
	ext := []any{}
	zeroCount := 0
	for _, field := range order {
		if value, ok := params[field]; ok {
			grade, _ := seatGrade(value, 3)
			if grade == 0 {
				zeroCount++
				grade = 8
			}
			ext = append(ext, map[string]any{"code": mapping[field], "value": grade})
		}
	}
	if hasHeat && zeroCount == 5 {
		return map[string]any{"code": code, "value": 2}, nil
	}
	return map[string]any{"code": code, "value": 1, "extCmd": ext}, nil
}
