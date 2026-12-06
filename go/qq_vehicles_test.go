package cherysdk

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func TestQQVehicles(t *testing.T) {
	for _, body := range []string{`[{"vinCode":"LAAAAAAAAAAAAAAAA"}]`, `[]`} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != "GET" || r.URL.Host != "qq-app.mychery.com" || r.URL.Path != "/iapp/appUserCar/v2/myCarList" {
				t.Fatal("wrong account route")
			}
			raw, _ := io.ReadAll(r.Body)
			if len(raw) != 0 {
				t.Fatal("GET body")
			}
			if r.Header.Get("Authorization2") != "fixture-app" || r.Header.Get("Authorization") != "" || r.Header.Get("x-Rc-Pwd") != "" {
				t.Fatal("wrong credentials")
			}
			return response(200, `{"code":0,"data":`+body+`}`), nil
		})
		rows, e := c.QQVehicles(context.Background())
		if e != nil || calls != 1 {
			t.Fatal(e)
		}
		if body == `[]` && len(rows) != 0 {
			t.Fatal("fallback must not occur")
		}
	}
	for _, body := range []string{`null`, `{}`, `[{}]`, `[{"vinCode":"wrong"}]`} {
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) { return response(200, `{"code":0,"data":`+body+`}`), nil })
		if _, e := c.QQVehicles(context.Background()); e == nil {
			t.Fatal("invalid vehicle list")
		}
	}
}
