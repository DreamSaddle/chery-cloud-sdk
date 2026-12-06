package cherysdk

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"
)

func TestSTSPExpandedTypedMappings(t *testing.T) {
	cases := []struct {
		action string
		params map[string]any
		code   string
		value  any
	}{{"unlock", map[string]any{"lockType": "1"}, "Fortification", "1"}, {"engine_start", map[string]any{"controlType": "1"}, "StartVehicle", 1}, {"engine_stop", map[string]any{"controlType": "0"}, "StartVehicle", 2}, {"engine", map[string]any{"controlType": "1"}, "StartVehicle", 1}, {"tailgate_open", map[string]any{"controlType": "1"}, "TRUNK_DOOR", 1}, {"tailgate_close", map[string]any{"controlType": "0"}, "TRUNK_DOOR", 2}, {"back_lock_control", map[string]any{}, "TRUNK_DOOR", 1}, {"window_close", map[string]any{"controlType": "0"}, "WINDOW_ALL", 2}, {"window_vent", map[string]any{"controlType": "2"}, "WINDOW_ALL", 1}}
	for _, x := range cases {
		v, e := stspCommand(x.action, x.params)
		if e != nil || v["code"] != x.code || v["value"] != x.value {
			t.Fatal(x.action, v, e)
		}
	}
	v, e := stspCommand("window_open", map[string]any{"controlType": "1"})
	if e != nil || v["code"] != "WinSkylight" {
		t.Fatal(v, e)
	}
	ext := v["extCmd"].([]any)
	for i, name := range []string{"leftBackWindow", "rightBackWindow", "leftFrontWindow", "rightFrontWindow"} {
		child := ext[i].(map[string]any)
		if child["code"] != name || child["value"] != 2 {
			t.Fatal("window ext")
		}
	}
	for _, action := range []string{"find_car", "sunroof", "unknown"} {
		if _, e := stspCommand(action, map[string]any{}); e == nil {
			t.Fatal("unsupported automatic mapping")
		}
	}
}
func TestSTSPExperimentalValidation(t *testing.T) {
	valid := []map[string]any{{"code": "REMOTE_START_UP", "value": 0}, {"code": "POWER_ON_OFF", "value": 2}, {"code": "BATTERY_BAG_HEAT", "preOutTime": 123}, {"code": "WinSkylight", "extCmd": []any{map[string]any{"code": "leftBackWindow", "value": 2}}}, {"code": "custom", "value": nil, "flag": true}}
	for _, v := range valid {
		if _, e := validateSTSPCommand(v); e != nil {
			t.Fatal(e)
		}
	}
	invalid := []map[string]any{nil, {}, {"code": ""}, {"code": "bad\n"}, {"code": "x", "value": map[string]any{}}, {"code": "x", "value": math.NaN()}, {"code": "x", "extCmd": []any{"bad"}}, {"code": "x", "extCmd": []any(nil)}, {"code": "x", "vin": "override"}, {"code": "x", "unsafe-field": 1}, {"code": "x", "preOutTime": []any{1}}, {"code": "x", "value": strings.Repeat("x", 65536)}}
	deep := map[string]any{"code": "leaf"}
	for i := 0; i < 8; i++ {
		deep = map[string]any{"code": "node", "extCmd": []any{deep}}
	}
	invalid = append(invalid, deep)
	wide := []any{}
	for i := 0; i < 33; i++ {
		wide = append(wide, map[string]any{"code": "x"})
	}
	invalid = append(invalid, map[string]any{"code": "x", "extCmd": wide})
	for _, v := range invalid {
		if _, e := validateSTSPCommand(v); e == nil {
			t.Fatal("invalid raw command accepted")
		}
	}
}
func TestSTSPExperimentalPlatformAndWire(t *testing.T) {
	stspFixture(t)
	ctx := context.Background()
	key := []byte("0123456789abcdef")
	platform := "2"
	catalog, commands := 0, 0
	c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "car-manage/list") {
			catalog++
			return response(200, `{"status":200,"data":[{"vin":"`+testVIN+`","platform":`+platform+`}]}`), nil
		}
		commands++
		if !strings.HasSuffix(r.URL.Path, "/remoteControl") {
			t.Fatal("raw changed endpoint")
		}
		var wire map[string]any
		json.NewDecoder(r.Body).Decode(&wire)
		raw, _ := stspDecodeBody(text(wire["body"]))
		plain, e := stspAES(raw, key, true)
		if e != nil {
			t.Fatal(e)
		}
		var body map[string]any
		json.Unmarshal(plain, &body)
		if body["vin"] != testVIN || body["userId"] != "auth-user" || body["modelCode"] != "CustomEV" || body["pcode"] != "1234" || len(body) != 5 {
			t.Fatal("raw outer body", body)
		}
		cmd := body["command"].(map[string]any)
		if cmd["code"] != "BATTERY_BAG_HEAT" || cmd["preOutTime"] != float64(123) {
			t.Fatal("raw command", cmd)
		}
		encrypted, _ := stspAES([]byte(`{"sendId":"experimental-send"}`), key, false)
		return response(200, fmt.Sprintf(`{"status":"SUCCEED","errorCode":200,"body":%q}`, base64.StdEncoding.EncodeToString(encrypted))), nil
	})
	c.session.SDK["stspUserId"] = "stsp-user"
	binding, _ := json.Marshal([]string{"fixture-sdk", "stsp-user", c.session.DeviceID})
	c.stsp = stspSession{binding: string(binding), userID: "auth-user", key: key}
	ticket, e := c.SubmitSTSPExperimental(ctx, testVIN, map[string]any{"code": "BATTERY_BAG_HEAT", "preOutTime": 123}, "CustomEV", "1234")
	if e != nil || ticket.Platform != 2 || ticket.Seq != "experimental-send" || !ticket.Accepted || commands != 1 {
		t.Fatal(ticket, e)
	}
	platform = "0"
	if _, e = c.SubmitSTSPExperimental(ctx, testVIN, map[string]any{"code": "REMOTE_START_UP", "value": 0}, "", ""); e == nil || commands != 1 {
		t.Fatal("non STSP accepted")
	}
	before := catalog
	for _, vin := range []string{"", testVIN + "\n", strings.ToLower(testVIN)} {
		if _, e = c.SubmitSTSPExperimental(ctx, vin, map[string]any{"code": "x"}, "", ""); e == nil {
			t.Fatal("invalid explicit VIN")
		}
	}
	if _, e = c.SubmitSTSPExperimental(ctx, testVIN, map[string]any{"code": "x", "path": "evil"}, "", ""); e == nil {
		t.Fatal("reserved field")
	}
	if catalog != before {
		t.Fatal("bad raw input queried catalog")
	}
}
