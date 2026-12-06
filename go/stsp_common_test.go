package cherysdk

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestSTSPCommonVectors(t *testing.T) {
	data, _ := os.ReadFile("testdata/stsp_common_vectors.json")
	var f struct {
		Controls []struct {
			Action  string
			Params  map[string]any
			Command map[string]any
		}
		Invalid []struct {
			Action string
			Params map[string]any
		}
		Capabilities []any
	}
	if e := json.Unmarshal(data, &f); e != nil {
		t.Fatal(e)
	}
	for _, c := range f.Controls {
		got, e := stspCommand(c.Action, c.Params)
		if e != nil {
			t.Fatal(e)
		}
		raw, _ := json.Marshal(got)
		var normalized map[string]any
		json.Unmarshal(raw, &normalized)
		if !reflect.DeepEqual(normalized, c.Command) {
			t.Fatalf("%s: %v", c.Action, got)
		}
	}
	for _, c := range f.Invalid {
		if _, e := stspCommand(c.Action, c.Params); e == nil {
			t.Fatalf("accepted %v", c)
		}
	}
	for i, body := range f.Capabilities {
		view := STSPControls(body)["controls"].(map[string]any)
		lock := view["lock"].(map[string]any)
		air := view["air"].(map[string]any)
		if i == 0 {
			if lock["service_listed"] != true || air["service_listed"] != false {
				t.Fatal(view)
			}
		} else if lock["service_listed"] != nil {
			t.Fatal(view)
		}
		for _, value := range view {
			row := value.(map[string]any)
			if row["hardware"] != nil || row["account_authorized"] != nil || row["executable"] != nil {
				t.Fatal(row)
			}
		}
	}
}

func TestSTSPProfileUsesFuns(t *testing.T) {
	p, e := VehicleProfile(map[string]any{"platform": 2}, "chery", map[string]any{"funs": []any{map[string]any{"cmdCode": "00717"}}})
	if e != nil || p["electric_tailgate_control_listed"] != true || p["electric_tailgate_open_authorized"] != nil {
		t.Fatal(p, e)
	}
}
