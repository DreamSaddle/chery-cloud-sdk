package cherysdk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

func TestExpandedControlGoldenRequests(t *testing.T) {
	raw, _ := os.ReadFile("testdata/control_vectors.json")
	var fixture struct {
		CanonicalCases []struct {
			Body     map[string]any
			Expected string
		} `json:"canonical_cases"`
		Cases []struct {
			Action, Path     string
			Params, Expected map[string]any
		}
	}
	if e := decode(raw, &fixture); e != nil {
		t.Fatal(e)
	}
	for _, edge := range fixture.CanonicalCases {
		s, e := canonical(edge.Body)
		if e != nil || s != edge.Expected {
			t.Fatal("canonical edge case")
		}
	}
	for _, row := range fixture.Cases {
		t.Run(row.Action, func(t *testing.T) {
			calls := 0
			c := fakeClient(t, func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.Path != row.Path || req.Header.Get("x-Rc-Pwd") != "opaque-test" {
					t.Fatal("control path/header")
				}
				b, _ := io.ReadAll(req.Body)
				var body map[string]any
				if e := decode(b, &body); e != nil {
					t.Fatal(e)
				}
				if text(body["vin"]) != testVIN || text(body["clientType"]) != "1" || text(body["seq"]) == "" {
					t.Fatal("common fields")
				}
				delete(body, "vin")
				delete(body, "seq")
				delete(body, "clientType")
				actual, _ := compact(body)
				expected, _ := compact(row.Expected)
				if string(actual) != string(expected) {
					t.Fatal("wire parameters differ")
				}
				return response(200, `{"code":"A00079"}`), nil
			})
			if e := c.SetControlCredential("opaque-test"); e != nil {
				t.Fatal(e)
			}
			ticket, e := c.SubmitUnverified(context.Background(), "", row.Action, row.Params, true)
			if e != nil || !ticket.Accepted || calls != 1 {
				t.Fatalf("control failed: %v", e)
			}
		})
	}
}
func TestExpandedControlGuards(t *testing.T) {
	c := fakeClient(t, func(req *http.Request) (*http.Response, error) { t.Fatal("unexpected network"); return nil, nil })
	cases := []struct {
		action string
		params map[string]any
	}{
		{"heating_control", map[string]any{"mainSwitch": 1, "airType": 0}},
		{"warm_power", map[string]any{"value": "0"}},
		{"warm_power", map[string]any{"value": "2", "code": "other"}},
		{"eagle_eye_find_car", map[string]any{"eagleEyeCtrlType": 2}},
		{"ota_upgrade_plan", map[string]any{"otaTaskId": "synthetic", "planList": []any{"date"}}},
		{"charge_appoint_control", map[string]any{"mainSwitch": 1, "chargeAppointPlans": []any{map[string]any{"switchStatus": "1", "startTime": 480}}}},
	}
	for _, row := range cases {
		if _, e := c.SubmitUnverified(context.Background(), "", row.action, row.params, true); e == nil {
			t.Fatal("invalid accepted")
		}
	}
	if _, e := c.Controls().WarmPower(context.Background(), "", map[string]any{"value": "2"}, false); e == nil {
		t.Fatal("opt-in missing")
	}
	if e := c.SetControlCredential("bad\r\nvalue"); e == nil {
		t.Fatal("header injection")
	}
	if len(ControlCatalog()) != 53 {
		t.Fatal("catalog count")
	}
	// json.Number from common JSON decoders remains supported for integer wire fields.
	if _, e := prepareControl("sentinel_mode", map[string]any{"controlType": json.Number("1")}); e != nil {
		t.Fatal(e)
	}
}
