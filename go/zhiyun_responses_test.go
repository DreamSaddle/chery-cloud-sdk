package cherysdk

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

func TestZhiyunResponseVectors(t *testing.T) {
	b, e := os.ReadFile("testdata/zhiyun_response_vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		States []struct {
			Name          string
			Raw, Expected map[string]any
		} `json:"state_cases"`
		Receipts []struct {
			Status          string `json:"legacy_status"`
			Result, Message string
			Raw, Expected   map[string]any
		} `json:"receipt_cases"`
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	equal := func(a, b any) {
		t.Helper()
		aa, _ := json.Marshal(a)
		bb, _ := json.Marshal(b)
		if string(aa) != string(bb) {
			t.Fatal("normalized mismatch", string(aa), string(bb))
		}
	}
	for _, r := range f.States {
		t.Run(r.Name, func(t *testing.T) { equal(NormalizeZhiyunState(r.Raw), r.Expected) })
	}
	for _, r := range f.Receipts {
		equal((ZhiyunReceipt{Status: r.Status, Result: r.Result, Message: r.Message, State: r.Raw}).Normalized(), r.Expected)
	}
}
func TestZhiyunNormalizedStateAndError(t *testing.T) {
	h := &zyFake{replies: []string{`{"resultCode":"0200","data":{"vin":"LAAAAAAAAAAAAAAAA","airState":"1"}}`}}
	c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
	s, e := c.NormalizedVehicleState(context.Background(), "LAAAAAAAAAAAAAAAA")
	if e != nil || s["air"] != "on" || len(h.calls) != 1 {
		t.Fatal("query", e)
	}
	n := (&ZhiyunError{"service", "0838", "无操作权限"}).Normalized()
	if n["code"] != "0838" || n["automatic_retry"] != false || n["message"] != "无操作权限" {
		t.Fatal("error normalization")
	}
}
