package cherysdk
import("encoding/json";"os";"reflect";"strings";"testing")
func TestCheryFeatureEvidence(t *testing.T){b,e:=os.ReadFile("testdata/vehicle_capability_vectors.json");if e!=nil{t.Fatal(e)};var f map[string]any;if e=json.Unmarshal(b,&f);e!=nil{t.Fatal(e)}
 for _,raw:=range f["chery_feature_cases"].([]any){row:=raw.(map[string]any);before,_:=json.Marshal(row);out:=CheryFeatures(row["vehicle"].(map[string]any),row["permissions"]);encoded,_:=json.Marshal(out);var result any;_ = json.Unmarshal(encoded,&result)
  for path,expected:=range row["expected_paths"].(map[string]any){actual:=result;for _,k:=range strings.Split(path,"."){actual=actual.(map[string]any)[k]};if !reflect.DeepEqual(actual,expected){t.Fatalf("%s %s: %v != %v",row["name"],path,actual,expected)}}
  after,_:=json.Marshal(row);if string(before)!=string(after){t.Fatal("mutated inputs")};if strings.Contains(string(encoded),"synthetic-address")||strings.Contains(string(encoded),"key.example"){t.Fatal("metadata disclosure")}}
}
