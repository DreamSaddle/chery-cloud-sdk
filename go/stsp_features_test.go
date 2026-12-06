package cherysdk
import("testing";"encoding/json";"os";"reflect")
func TestSTSPFeatureVectors(t *testing.T){
 var f struct{Valid []struct{Feature string;Params map[string]any;Command map[string]any};Invalid []struct{Feature string;Params map[string]any}}
 data,e:=os.ReadFile("testdata/stsp_feature_vectors.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(data,&f);e!=nil{t.Fatal(e)}
 for _,c:=range f.Valid{out,e:=STSPFeatureCommand(c.Feature,c.Params);if e!=nil{t.Fatal(c.Feature,e)};raw,_:=json.Marshal(out);var normalized map[string]any;json.Unmarshal(raw,&normalized);if !reflect.DeepEqual(normalized,c.Command){t.Fatal(c.Feature,out,c.Command)}}
 for _,c:=range f.Invalid{if _,e:=STSPFeatureCommand(c.Feature,c.Params);e==nil{t.Fatal("accepted",c)}}
}

func TestSTSPFeatureCanonicalNumericMap(t *testing.T){v,e:=STSPFeatureCommand("rapid_cool",map[string]any{"enabled":json.Number("1.0")});if e!=nil||v["value"]!=float64(1){t.Fatal(v,e)}}
