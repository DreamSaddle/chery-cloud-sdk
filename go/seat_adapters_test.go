package cherysdk

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestSeatPlatformAdapters(t *testing.T) {
	mapping := map[string]string{"mSeatHeating": "dSeatHeatingState", "pSeatHeating": "pSeatHeatingState", "mSeatAiry": "dSeatVentilateState", "pSeatAiry": "pSeatVentilateState", "blSeatHeating": "lSeatHeatingState2", "brSeatHeating": "rSeatHeatingState2", "bmSeatHeating": "mSeatHeatingState2", "blSeatAiry": "lSeatVentilateState2", "brSeatAiry": "rSeatVentilateState2", "bmSeatAiry": "mSeatVentilateState2"}
	for field, target := range mapping {
		path, out, e := dtspControl("seat", map[string]any{field: "0", "times": 15})
		if e != nil || !strings.HasSuffix(path, "/airState") || out[target] != "0" || out["airTime"] != "15" || len(out) != 2 {
			t.Fatal(field, out, e)
		}
	}
	for _, params := range []map[string]any{{}, {"times": 15}, {"mSeatHeating": "4"}, {"mSeatAiry": "-1"}, {"mSeatHeating": "01"}, {"mSeatHeating": true}, {"mSeatHeating": "1", "times": 0}, {"mSeatHeating": "1", "airControlType": "1"}, {"thrLeftSeatHeating": "1"}} {
		if _, _, e := dtspControl("seat", params); e == nil {
			t.Fatal("invalid DTSP seat accepted", params)
		}
	}
	heat := map[string]string{"mSeatHeating": "LEFTHEAT", "pSeatHeating": "RIGHTHEAT", "blSeatHeating": "BACKLEFTHEAT", "bmSeatHeating": "BACKMIDDLEHEAT", "brSeatHeating": "BACKRIGHTHEAT"}
	for field, target := range heat {
		out, e := stspCommand("seat", map[string]any{field: "0"})
		if e != nil || out["code"] != "SEAT_HEATING" || out["value"] != 1 {
			t.Fatal(out, e)
		}
		entry := out["extCmd"].([]any)[0].(map[string]any)
		if entry["code"] != target || entry["value"] != 8 {
			t.Fatal("STSP heat off")
		}
	}
	out, e := stspCommand("seat", map[string]any{"mSeatHeating": "0", "pSeatHeating": "0", "blSeatHeating": "0", "bmSeatHeating": "0", "brSeatHeating": "0"})
	if e != nil || out["value"] != 2 || out["extCmd"] != nil {
		t.Fatal("all heat off", out, e)
	}
	out, e = stspCommand("seat", map[string]any{"mSeatAiry": "0", "pSeatAiry": "3"})
	if e != nil || out["code"] != "SEAT_VEN" || out["value"] != 1 {
		t.Fatal(out, e)
	}
	ext := out["extCmd"].([]any)
	if ext[0].(map[string]any)["code"] != "LEFTBLOW" || ext[0].(map[string]any)["value"] != 8 || ext[1].(map[string]any)["code"] != "RIGHTBLOW" || ext[1].(map[string]any)["value"] != 3 {
		t.Fatal("vent ext")
	}
	out, e = stspCommand("seat", map[string]any{"mSeatAiry": "0", "pSeatAiry": "0"})
	if e != nil || out["value"] != 1 || len(out["extCmd"].([]any)) != 2 {
		t.Fatal("vent all off must keep ext")
	}
	for _, params := range []map[string]any{{}, {"times": 15}, {"mSeatHeating": "1", "times": 15}, {"mSeatHeating": "1", "mSeatAiry": "1"}, {"blSeatAiry": "1"}, {"thrLeftSeatHeating": "1"}, {"mSeatHeating": "4"}, {"mSeatHeating": "-1"}, {"mSeatHeating": "01"}, {"mSeatAiry": true}} {
		if _, e := stspCommand("seat", params); e == nil {
			t.Fatal("invalid STSP seat accepted", params)
		}
	}
	if e := validateRawControl("seat", map[string]any{"thrLeftSeatHeating": "4"}); e != nil {
		t.Fatal("NTSP third row", e)
	}
	for _, p := range []map[string]any{{}, {"times": 15}, {"mSeatHeating": "4"}, {"thrLeftSeatHeating": "5"}} {
		if e := validateRawControl("seat", p); e == nil {
			t.Fatal("invalid NTSP seat")
		}
	}
}
func TestSeatDTSPAndSTSPPublicSubmission(t *testing.T) {
	for _, platform := range []string{"1", "2"} {
		t.Run(platform, func(t *testing.T) {
			key := []byte("0123456789abcdef")
			calls := 0
			c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Path, "car-manage/list") {
					return response(200, `{"status":200,"data":[{"vin":"`+testVIN+`","platform":`+platform+`}]}`), nil
				}
				calls++
				var wire map[string]any
				json.NewDecoder(r.Body).Decode(&wire)
				if platform == "1" {
					if !strings.HasSuffix(r.URL.Path, "/vehicleCommand/airState") {
						t.Fatal("DTSP endpoint")
					}
					var data map[string]any
					json.Unmarshal([]byte(text(wire["data"])), &data)
					if data["dSeatHeatingState"] != "0" || data["pSeatVentilateState"] != "3" || data["airTime"] != "15" || data["airState"] != nil || data["airType"] != nil {
						t.Fatal("DTSP standalone seat payload", data)
					}
					return response(200, `{"resultCode":200,"data":{"seq":"seat-seq"}}`), nil
				}
				if !strings.HasSuffix(r.URL.Path, "/remoteControl") {
					t.Fatal("STSP endpoint")
				}
				raw, _ := stspDecodeBody(text(wire["body"]))
				plain, e := stspAES(raw, key, true)
				if e != nil {
					t.Fatal(e)
				}
				var data map[string]any
				json.Unmarshal(plain, &data)
				cmd := data["command"].(map[string]any)
				if cmd["code"] != "SEAT_HEATING" || cmd["value"] != float64(1) || cmd["extCmd"].([]any)[0].(map[string]any)["code"] != "LEFTHEAT" {
					t.Fatal("STSP nested seat command")
				}
				encrypted, _ := stspAES([]byte(`{"sendId":"seat-seq"}`), key, false)
				return response(200, fmt.Sprintf(`{"status":"SUCCEED","errorCode":200,"body":%q}`, base64.StdEncoding.EncodeToString(encrypted))), nil
			})
			c.session.SDK["dtspUserId"] = "dtsp-user"
			c.session.SDK["stspUserId"] = "stsp-user"
			binding, _ := json.Marshal([]string{"fixture-sdk", "stsp-user", c.session.DeviceID})
			c.stsp = stspSession{binding: string(binding), userID: "auth-user", key: key}
			params := map[string]any{"mSeatHeating": "2"}
			if platform == "1" {
				params = map[string]any{"mSeatHeating": "0", "pSeatAiry": "3", "times": 15}
			}
			ticket, e := c.SubmitUnverified(context.Background(), testVIN, "seat", params, true)
			if e != nil || ticket.Seq != "seat-seq" || !ticket.Accepted || calls != 1 {
				t.Fatal(ticket, e, calls)
			}
		})
	}
}
