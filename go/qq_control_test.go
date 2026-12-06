package cherysdk

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestQQControls(t *testing.T) {
	for _, action := range []string{"lock", "unlock", "window_open", "window_close", "window_vent", "air_on", "air_off"} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if !strings.HasPrefix(r.URL.Path, "/asc/v1/vc/") {
				t.Fatal("catalog or unexpected route")
			}
			var b map[string]any
			if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
				t.Fatal(err)
			}
			if b["vin"] != testVIN || b["clientType"] != float64(1) || !strings.HasPrefix(text(b["seq"]), testVIN+"-") {
				t.Fatal("invalid command identity")
			}
			if action == "air_on" && (b["temperature"] != "25" || b["times"] != "5" || b["airControlType"] != "1") {
				t.Fatal("invalid air command")
			}
			return response(200, `{"code":"A00079"}`), nil
		})
		ticket, err := c.QQControl(context.Background(), testVIN, action)
		if err != nil || !ticket.Accepted || ticket.Action != action || calls != 1 {
			t.Fatal(action, err)
		}
		if _, err = c.QQControl(context.Background(), testVIN, "find_car"); err == nil {
			t.Fatal("unsupported action")
		}
		if _, err = c.QQControl(context.Background(), testVIN+"\n", "lock"); err == nil {
			t.Fatal("invalid VIN")
		}
		if calls != 1 {
			t.Fatal("invalid input sent request")
		}
	}
}

func TestQQChargingSchedule(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			if r.URL.Path != "/asc/v1/vc/chargeAppointControl" {
				t.Fatal("wrong schedule route")
			}
			want := float64(0)
			if enabled {
				want = 1
			}
			if b["mainSwitch"] != want {
				t.Fatal("wrong main switch")
			}
			p := b["chargeAppointPlans"].([]any)[0].(map[string]any)
			if p["startTime"] != float64(1435) || p["timeConsuming"] != float64(545) || p["switchStatus"] != float64(1) {
				t.Fatal("wrong schedule minutes/switch")
			}
			return response(200, `{"code":"A00079"}`), nil
		})
		_, err := c.SetQQChargeSchedule(context.Background(), testVIN, "23:55", "09:00", []int{1, 2, 3, 4, 5, 6, 7}, enabled, true)
		if err != nil || calls != 1 {
			t.Fatal(err)
		}
		for _, days := range [][]int{nil, {1, 1}, {0}, {8}} {
			if _, err = c.SetQQChargeSchedule(context.Background(), testVIN, "23:55", "09:00", days, true, true); err == nil {
				t.Fatal("invalid days")
			}
		}
		if _, err = c.SetQQChargeSchedule(context.Background(), testVIN, "24:00", "09:00", []int{1}, true, true); err == nil {
			t.Fatal("invalid time")
		}
		if _, err = c.ControlQQCharging(context.Background(), testVIN, true, false); err == nil {
			t.Fatal("unguarded charging")
		}
		if calls != 1 {
			t.Fatal("invalid request reached network")
		}
	}
	for _, enabled := range []bool{true, false} {
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			want := "0"
			if enabled {
				want = "1"
			}
			if b["controlType"] != want || r.URL.Path != "/asc/v1/vc/chargeStartStopControl" {
				t.Fatal("wrong charging command")
			}
			return response(200, `{"code":"A00079"}`), nil
		})
		if _, err := c.ControlQQCharging(context.Background(), testVIN, enabled, true); err != nil {
			t.Fatal(err)
		}
	}
}
