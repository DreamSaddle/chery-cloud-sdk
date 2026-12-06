package cherysdk

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestCapabilityVectors(t *testing.T) {
	b, e := os.ReadFile("testdata/vehicle_capability_vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Paths []struct {
			Body     map[string]any
			Path     []string
			Expected *bool
		} `json:"path_cases"`
		Listed []struct {
			Body     any
			ID       string `json:"id"`
			Expected *bool
		} `json:"listed_cases"`
		Profiles []struct {
			Vehicle     map[string]any
			Protocol    string
			Permissions any
			Expected    map[string]any
		} `json:"profile_cases"`
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	equal := func(a, b any) {
		t.Helper()
		aa, e := json.Marshal(a)
		if e != nil {
			t.Fatal(e)
		}
		bb, e := json.Marshal(b)
		if e != nil {
			t.Fatal(e)
		}
		if string(aa) != string(bb) {
			t.Fatalf("capability mismatch actual %s expected %s", aa, bb)
		}
	}
	for i, r := range f.Paths {
		before, _ := json.Marshal(r.Body)
		v, e := ZhiyunPermission(r.Body, r.Path)
		if e != nil {
			t.Fatalf("path %d: %v", i, e)
		}
		equal(v, r.Expected)
		after, _ := json.Marshal(r.Body)
		if string(before) != string(after) {
			t.Fatal("mutated tree")
		}
	}
	for i, r := range f.Listed {
		before, _ := json.Marshal(r.Body)
		v, e := CheryPermissionListed(r.Body, r.ID)
		if e != nil {
			t.Fatalf("listed %d: %v", i, e)
		}
		equal(v, r.Expected)
		after, _ := json.Marshal(r.Body)
		if string(before) != string(after) {
			t.Fatal("mutated permissions")
		}
	}
	for i, r := range f.Profiles {
		before, _ := json.Marshal([]any{r.Vehicle, r.Permissions})
		v, e := VehicleProfile(r.Vehicle, r.Protocol, r.Permissions)
		if e != nil {
			t.Fatalf("profile %d: %v", i, e)
		}
		equal(v, r.Expected)
		after, _ := json.Marshal([]any{r.Vehicle, r.Permissions})
		if string(before) != string(after) {
			t.Fatal("mutated metadata")
		}
		if v["electric_tailgate_hardware"] != nil {
			t.Fatal("guessed hardware")
		}
	}
}
func TestCapabilityInputBoundaries(t *testing.T) {
	for _, path := range [][]string{nil, {""}, {"1", "2", "3", "4", "5", "6", "7", "8", "9"}} {
		if _, e := ZhiyunPermission(nil, path); e == nil {
			t.Fatal("invalid path accepted")
		}
	}
	if _, e := CheryPermissionListed(nil, ""); e == nil {
		t.Fatal("invalid id accepted")
	}
	if _, e := VehicleProfile(nil, "other", nil); e == nil {
		t.Fatal("unknown protocol accepted")
	}
	for _, v := range []any{true, false, -1, 1.5, math.Inf(1), math.NaN(), float64(1e30), int64(9007199254740992), "-1", "1.0", ""} {
		if capabilityCode(v) != nil {
			t.Fatal("invalid code accepted")
		}
	}
	if v := capabilityCode(" 00717 "); v == nil || *v != "00717" {
		t.Fatal("leading zeros lost")
	}
}
func TestZhiyunPermissionsWireAndPreflight(t *testing.T) {
	const vin = "LAAAAAAAAAAAAAAAA"
	ctx := context.Background()
	for _, flag := range []any{"1", float64(0), true, "2", nil} {
		car := map[string]any{"vin": vin, "isBluetoothAuth": flag}
		cars, _ := json.Marshal(map[string]any{"resultCode": "0200", "data": map[string]any{"vehicleList": []any{car}}})
		h := &zyFake{replies: []string{string(cars), `{"resultCode":"0200","data":{"authoriy":{"children":[]}}}`}}
		c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
		body, e := c.Permissions(ctx, vin)
		if e != nil || body == nil {
			t.Fatal("read failed", e)
		}
		if len(h.calls) != 2 || h.calls[0]["serviceType"] != "900" || h.calls[1]["serviceType"] != "972" {
			t.Fatal("wrong service")
		}
		data := h.calls[1]["data"].(map[string]any)
		if data["vin"] != vin {
			t.Fatal("wrong target")
		}
		want := capabilityCode(flag)
		if want != nil && (*want == "0" || *want == "1") {
			if data["isBluetoothAuth"] != *want {
				t.Fatal("changed metadata flag")
			}
		} else if _, ok := data["isBluetoothAuth"]; ok {
			t.Fatal("invented auth flag")
		}
	}
	h := &zyFake{}
	c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
	if _, e := c.Permissions(ctx, ""); e == nil || len(h.calls) != 0 {
		t.Fatal("empty VIN request")
	}
	for _, list := range []string{`[]`, `[{"vin":"other"}]`, `[{"vin":"` + vin + `"},{"vin":"` + vin + `"}]`} {
		h = &zyFake{replies: []string{`{"resultCode":"0200","data":{"vehicleList":` + list + `}}`}}
		c, _ = NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
		if _, e := c.Permissions(ctx, vin); e == nil || len(h.calls) != 1 {
			t.Fatal("unbound/ambiguous VIN queried")
		}
	}
}
func TestZhiyunPermissionsRejectionAndDataShape(t *testing.T) {
	const vin = "LAAAAAAAAAAAAAAAA"
	cars := `{"resultCode":"0200","data":{"vehicleList":[{"vin":"` + vin + `"}]}}`
	for _, reply := range []string{`{"resultCode":"0838","resultMsg":"fixture denial"}`, `{"resultCode":"0200","data":[]}`, `{"resultCode":"0200","data":null}`, `{"resultCode":"0200","data":"invalid"}`} {
		h := &zyFake{replies: []string{cars, reply}}
		c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
		if _, e := c.Permissions(context.Background(), vin); e == nil || len(h.calls) != 2 {
			t.Fatal("bad response accepted/retried")
		}
		for _, call := range h.calls {
			if call["serviceType"] == "970" {
				t.Fatal("control issued")
			}
		}
	}
	h := &zyFake{replies: []string{cars, `{"resultCode":"0200","data":{}}`}}
	c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
	if body, e := c.Permissions(context.Background(), vin); e != nil || body == nil {
		t.Fatal("empty object rejected", e)
	}
}
