package cherysdk

import (
	"context"
	"fmt"
)

// QQControl submits a tested QQ3 NTSP action for an explicit authorized VIN.
// air_on uses 25 C for 5 minutes. Poll the returned ticket for execution.
func (c *Client) QQControl(ctx context.Context, vin, action string) (Ticket, error) {
	if !explicitNTSPVIN.MatchString(vin) {
		return Ticket{}, fmt.Errorf("invalid explicit VIN")
	}
	var path string
	var params map[string]any
	switch action {
	case "lock":
		path = "lockControl"
		params = map[string]any{"lockType": "0"}
	case "unlock":
		path = "lockControl"
		params = map[string]any{"lockType": "1"}
	case "window_open":
		path = "windowControl"
		params = map[string]any{"controlType": "1"}
	case "window_close":
		path = "windowControl"
		params = map[string]any{"controlType": "0"}
	case "window_vent":
		path = "windowControl"
		params = map[string]any{"controlType": "2"}
	case "air_on":
		path = "airControl"
		params = map[string]any{"airType": "0", "airControlType": "1", "temperature": "25", "times": "5"}
	case "air_off":
		path = "airControl"
		params = map[string]any{"airType": "0", "airControlType": "0"}
	default:
		return Ticket{}, fmt.Errorf("unsupported QQ control action")
	}
	return c.submitNTSP(ctx, vin, action, "/asc/v1/vc/"+path, params)
}
