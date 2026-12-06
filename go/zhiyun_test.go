package cherysdk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type zyFake struct {
	replies []string
	calls   []map[string]any
}

func (f *zyFake) Do(r *http.Request) (*http.Response, error) {
	var v map[string]any
	_ = json.NewDecoder(r.Body).Decode(&v)
	f.calls = append(f.calls, v)
	s := f.replies[0]
	f.replies = f.replies[1:]
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(s))}, nil
}
func TestZhiyunVectors(t *testing.T) {
	b, e := os.ReadFile("testdata/zhiyun_vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Cases []struct {
			Action, Instruction string
			Params              map[string]int
			Expected            map[string]any
		}
	}
	if e = json.Unmarshal(b, &fixture); e != nil {
		t.Fatal(e)
	}
	for _, v := range fixture.Cases {
		c := ZhiyunCommand{Action: v.Action, Minutes: 5, Temperature: 24, AirType: 1}
		for k, n := range v.Params {
			switch k {
			case "minutes":
				c.Minutes = n
			case "temperature":
				c.Temperature = n
			case "air_type":
				c.AirType = n
			case "sunroof_type":
				x := n
				c.SunroofType = &x
			}
		}
		code, p, e := c.Wire()
		actual, _ := json.Marshal(p)
		want, _ := json.Marshal(v.Expected)
		if e != nil || code != v.Instruction || string(actual) != string(want) {
			t.Fatalf("wire mismatch for %s", v.Action)
		}
	}
}
func TestZhiyunReceiptsAndBarrier(t *testing.T) {
	const vin = "LAAAAAAAAAAAAAAAA"
	cars := `{"resultCode":"0200","data":{"vehicleList":[{"vin":"` + vin + `"}]}}`
	accepted := `{"resultCode":"0200","data":{"result":"1","seq":"fixture-seq"}}`
	state := func(seq, result string) string {
		return `{"resultCode":"0200","data":{"vin":"` + vin + `","seq":"` + seq + `","result":"` + result + `","msg":"fixture"}}`
	}
	h := &zyFake{replies: []string{cars, accepted, state("old", "0"), state("fixture-seq", "5"), state("fixture-seq", "0")}}
	c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture-session"}, h)
	ctx := context.Background()
	ticket, e := c.Submit(ctx, ZhiyunCommand{Action: "lock"}, vin, ZhiyunCredential{Mode: "native_passwordless"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Submit(ctx, ZhiyunCommand{Action: "lock"}, vin, ZhiyunCredential{Mode: "native_passwordless"}); e == nil {
		t.Fatal("resubmitted")
	}
	for _, status := range []string{"pending", "requires_vehicle_confirmation", "succeeded"} {
		r, e := c.Receipt(ctx, ticket)
		if e != nil || r.Status != status {
			t.Fatal("receipt mismatch", r.Status, e)
		}
	}
	if c.OutstandingTicket() != nil {
		t.Fatal("ticket retained after success")
	}
	d := h.calls[1]["data"].(map[string]any)
	if _, ok := d["safePasswd"]; ok {
		t.Fatal("password must be omitted")
	}
}
func TestZhiyunMissingSequenceAndChallenge(t *testing.T) {
	const cars = `{"resultCode":"0200","data":{"vehicleList":[{"vin":"LAAAAAAAAAAAAAAAA"}]}}`
	h := &zyFake{replies: []string{cars, `{"resultCode":"0200","data":{"result":"1"}}`}}
	c, _ := NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
	_, e := c.Submit(context.Background(), ZhiyunCommand{Action: "lock"}, "LAAAAAAAAAAAAAAAA", ZhiyunCredential{Mode: "native_passwordless"})
	if e == nil {
		t.Fatal("missing seq accepted")
	}
	_, e = c.Submit(context.Background(), ZhiyunCommand{Action: "lock"}, "LAAAAAAAAAAAAAAAA", ZhiyunCredential{Mode: "native_passwordless"})
	if e == nil || len(h.calls) != 2 {
		t.Fatal("uncertain resubmitted")
	}
	h = &zyFake{replies: []string{`{"resultCode":"0200"}`, `{"resultCode":"0843","resultMsg":"device challenge"}`}}
	c, _ = NewZhiyunClient(ZhiyunSession{"own-device", "fixture"}, h)
	e = c.Login(context.Background(), "00000000000", "123456")
	z, ok := e.(*ZhiyunError)
	if !ok || z.Code != "0843" || len(h.calls) != 2 {
		t.Fatal("challenge not retained")
	}
	if c.ExportSession().GlobalID != "" {
		t.Fatal("old session retained")
	}
}
