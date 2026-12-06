package cherysdk

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
)

// QQChargeSchedule returns the raw NTSP charging schedule without sending controls.
func (c *Client) QQChargeSchedule(ctx context.Context, vin string) (any, error) {
	return c.QueryNTSPVehicle(ctx, vin, "/asd/v1/vehicle/charge", nil)
}

// SetQQChargeSchedule replaces the schedule with one recurring HH:mm plan.
// Weekdays are unique protocol values 1..7. Equal start/end and deletion are unsupported.
func (c *Client) SetQQChargeSchedule(ctx context.Context, vin, start, end string, weekdays []int, enabled, planEnabled bool) (Ticket, error) {
	if !explicitNTSPVIN.MatchString(vin) {
		return Ticket{}, fmt.Errorf("invalid explicit VIN")
	}
	minute := func(s string) (int, error) {
		if !regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$`).MatchString(s) {
			return 0, fmt.Errorf("expected HH:mm")
		}
		h, _ := strconv.Atoi(s[:2])
		m, _ := strconv.Atoi(s[3:])
		return h*60 + m, nil
	}
	a, e := minute(start)
	if e != nil {
		return Ticket{}, e
	}
	b, e := minute(end)
	if e != nil {
		return Ticket{}, e
	}
	duration := (b - a + 1440) % 1440
	if duration == 0 || len(weekdays) == 0 {
		return Ticket{}, fmt.Errorf("invalid duration or weekdays")
	}
	seen := map[int]bool{}
	for _, v := range weekdays {
		if v < 1 || v > 7 || seen[v] {
			return Ticket{}, fmt.Errorf("invalid weekdays")
		}
		seen[v] = true
	}
	main, plan := 0, 0
	if enabled {
		main = 1
	}
	if planEnabled {
		plan = 1
	}
	p := map[string]any{"mainSwitch": main, "chargeAppointPlans": []any{map[string]any{"switchStatus": plan, "startTime": a, "timeConsuming": duration, "cycleData": append([]int(nil), weekdays...)}}}
	return c.submitNTSP(ctx, vin, "charge_appoint_control", "/asc/v1/vc/chargeAppointControl", p)
}

// ControlQQCharging starts/stops charging immediately; QQ3 live verification is pending.
func (c *Client) ControlQQCharging(ctx context.Context, vin string, enabled, allowUnverified bool) (Ticket, error) {
	if !explicitNTSPVIN.MatchString(vin) {
		return Ticket{}, fmt.Errorf("invalid explicit VIN")
	}
	if !allowUnverified {
		return Ticket{}, fmt.Errorf("QQ charging start/stop requires explicit opt-in")
	}
	value := "0"
	if enabled {
		value = "1"
	}
	return c.submitNTSP(ctx, vin, "charge_start_stop_control", "/asc/v1/vc/chargeStartStopControl", map[string]any{"controlType": value})
}
