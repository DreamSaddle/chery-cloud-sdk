package cherysdk

import (
	"context"
	"fmt"
	"strings"
)

func responseMessage(v map[string]any) string {
	for _, key := range []string{"message", "msg", "description"} {
		if s, ok := v[key].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// StartEngine supplies an explicit runtime in minutes. 15 was verified on the bound vehicle.
func (c *Client) StartEngine(ctx context.Context, vin string, minutes int) (Ticket, error) {
	if minutes <= 0 {
		return Ticket{}, fmt.Errorf("minutes must be positive; supported durations depend on vehicle")
	}
	return c.submit(ctx, vin, "engine_start", unverifiedPaths["engine"], map[string]any{"controlType": "1", "times": minutes})
}
func (c *Client) StopEngine(ctx context.Context, vin string, allowUnverified bool) (Ticket, error) {
	if !allowUnverified {
		return Ticket{}, fmt.Errorf("engine stop is not live-tested; explicit opt-in required")
	}
	return c.submit(ctx, vin, "engine_stop", unverifiedPaths["engine"], map[string]any{"controlType": "0", "times": 15})
}

// ControlWindows supports open, close and vent. A matching final receipt is required.
func (c *Client) ControlWindows(ctx context.Context, vin, mode string) (Ticket, error) {
	modes := map[string]string{"close": "0", "open": "1", "vent": "2"}
	value, ok := modes[mode]
	if !ok {
		return Ticket{}, fmt.Errorf("window mode must be open, close or vent")
	}
	return c.submit(ctx, vin, "window_"+mode, unverifiedPaths["window"], map[string]any{"controlType": value})
}
func (c *Client) ControlTailgate(ctx context.Context, vin, mode string, allowUnverified bool) (Ticket, error) {
	if !allowUnverified {
		return Ticket{}, fmt.Errorf("tailgate is not live-tested; explicit opt-in required")
	}
	if mode != "open" && mode != "close" {
		return Ticket{}, fmt.Errorf("tailgate mode must be open or close")
	}
	value := "0"
	if mode == "open" {
		value = "1"
	}
	return c.submit(ctx, vin, "tailgate_"+mode, unverifiedPaths["tailgate"], map[string]any{"controlType": value})
}
func validateRawControl(action string, p map[string]any) error {
	if action == "seat" {
		intents := 0
		for field, value := range p {
			if field == "times" {
				continue
			}
			max := 3
			if strings.HasPrefix(field, "thr") {
				max = 4
			}
			if _, e := seatGrade(value, max); e != nil {
				return e
			}
			intents++
		}
		if intents == 0 {
			return fmt.Errorf("seat requires at least one seat intent")
		}
	}

	_, hasControlType := p["controlType"]
	if action == "engine" || (action == "window" && hasControlType) || action == "tailgate" {
		s, ok := p["controlType"].(string)
		if !ok || (s != "0" && s != "1" && (action != "window" || s != "2")) {
			return fmt.Errorf("controlType must use the protocol string enum")
		}
	}
	needsTime := (action == "engine" && p["controlType"] == "1") || (action == "air" && p["airControlType"] == "1") || (action == "front_windshield" && p["frontWindshieldHeat"] == "1")
	if needsTime {
		valid := false
		if action == "air" {
			s, ok := p["times"].(string)
			if ok && s != "" {
				valid = true
				positive := false
				for _, r := range s {
					if r < '0' || r > '9' {
						valid = false
					}
					if r > '0' && r <= '9' {
						positive = true
					}
				}
				valid = valid && positive
			}
		} else {
			n, ok := p["times"].(int)
			valid = ok && n > 0
		}
		if !valid {
			return fmt.Errorf("times must be positive; air uses string, engine/front windshield use int")
		}
	}
	if action == "seat" {
		if n, ok := p["times"]; ok {
			v, ok := n.(int)
			if !ok || v <= 0 {
				return fmt.Errorf("seat times must be a positive integer")
			}
		}
	}
	if action == "sunroof" {
		_, a := p["skylightType"].(string)
		_, b := p["controlType"].(string)
		if !a || !b {
			return fmt.Errorf("sunroof requires skylightType and controlType strings")
		}
	}
	return nil
}
