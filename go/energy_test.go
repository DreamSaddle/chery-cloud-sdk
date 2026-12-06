package cherysdk

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestEnergyVectors(t *testing.T) {
	b, e := os.ReadFile("testdata/energy_vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Cases []struct {
			Name     string
			State    map[string]any
			Expected VehicleEnergy
		}
	}
	if e = json.Unmarshal(b, &fixture); e != nil {
		t.Fatal(e)
	}
	for _, row := range fixture.Cases {
		t.Run(row.Name, func(t *testing.T) {
			s := VehicleState{Values: row.State}
			a, _ := json.Marshal(s.Energy())
			want, _ := json.Marshal(row.Expected)
			if string(a) != string(want) {
				t.Fatal("energy mismatch", string(a), string(want))
			}
			summary := s.Summary()
			for k, v := range map[string]*float64{"battery_percent": row.Expected.BatteryPercent, "electric_range": row.Expected.ElectricRange} {
				if summary[k] != energyScalar(v) {
					t.Fatal("summary mismatch", k)
				}
			}
		})
	}
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if energyNumber(n, false) != nil {
			t.Fatal("nonfinite accepted")
		}
	}
}
func TestEnergyPreservesFuelAndZero(t *testing.T) {
	s := VehicleState{Values: map[string]any{"oilSurplus": "49", "mileageSurplus": "621", "electricitySurplus": "0"}}
	v := s.Summary()
	if v["fuel_percent"] != "49" || v["remaining_range"] != "621" || v["battery_percent"] != float64(0) {
		t.Fatal("compatibility")
	}
	if s.Values["electricitySurplus"] != "0" {
		t.Fatal("mutated raw state")
	}
}
