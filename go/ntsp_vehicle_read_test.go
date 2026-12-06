package cherysdk

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func explicitReadClient(t *testing.T, handler func(*http.Request) (*http.Response, error)) *Client {
	t.Helper()
	c, e := NewClient(Options{HTTP: fakeHTTP(handler)})
	if e != nil {
		t.Fatal(e)
	}
	if e = c.ImportSession(Session{Version: 1, App: map[string]any{"accessToken": "fixture-app"}, SDK: map[string]any{"sdk_token": "fixture-sdk", "userId": "fixture-user"}}); e != nil {
		t.Fatal(e)
	}
	return c
}
func TestExplicitNTSPReadSkipsVehicleCatalog(t *testing.T) {
	calls := 0
	path := "/asd/v1/vehicle/charge"
	params := map[string]any{"scope": "current", "vin": testVIN}
	c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != strings.TrimRight(DefaultConfig().NTSPBase, "/")+path {
			t.Fatal("unexpected route", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "fixture-sdk" || r.Header.Get("userId") != "fixture-user" || r.Header.Get("sign") == "" {
			t.Fatal("native authentication missing")
		}
		var body map[string]any
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Fatal(e)
		}
		if body["vin"] != testVIN || body["scope"] != "current" {
			t.Fatal("explicit parameters lost")
		}
		return response(200, `{"code":"000000","body":{"chargingState":"0"}}`), nil
	})
	value, e := c.QueryNTSPVehicle(context.Background(), testVIN, path, params)
	if e != nil || value.(map[string]any)["chargingState"] != "0" || calls != 1 {
		t.Fatal("explicit query failed", e)
	}
	if len(params) != 2 || params["vin"] != testVIN || params["scope"] != "current" {
		t.Fatal("caller parameters changed")
	}
}
func TestExplicitNTSPReadPreflightMakesNoRequests(t *testing.T) {
	calls := 0
	c := explicitReadClient(t, func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("network must not be called")
	})
	for _, vin := range []string{"", strings.ToLower(testVIN), testVIN + "\n", testVIN[:16], strings.Replace(testVIN, "A", "I", 1), strings.Replace(testVIN, "A", "O", 1), strings.Replace(testVIN, "A", "Q", 1)} {
		if _, e := c.QueryNTSPVehicle(context.Background(), vin, "/asd/v1/rt/data", nil); e == nil {
			t.Fatal("invalid VIN accepted")
		}
	}
	for _, path := range []string{"/asc/v1/vc/lockControl", "/asd/v1/rt/data?extra=1", "https://example.invalid/asd/v1/rt/data"} {
		if _, e := c.QueryNTSPVehicle(context.Background(), testVIN, path, nil); e == nil {
			t.Fatal("non-allowlisted path accepted")
		}
	}
	for _, supplied := range []any{nil, true, "other", testVIN + "\n"} {
		if _, e := c.QueryNTSPVehicle(context.Background(), testVIN, "/asd/v1/rt/data", map[string]any{"vin": supplied}); e == nil {
			t.Fatal("conflicting VIN accepted")
		}
	}
	if calls != 0 {
		t.Fatal("invalid read caused a request")
	}
}
func TestExplicitNTSPStateBindsResponseVIN(t *testing.T) {
	for _, body := range []string{`{"vin":"LAAAAAAAAAAAAAAAA","electricitySurplus":"42"}`, `"{\"vin\":\"LAAAAAAAAAAAAAAAA\",\"electricitySurplus\":\"42\"}"`} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if !strings.HasSuffix(r.URL.Path, "/asd/v1/rt/data") {
				t.Fatal("catalog or wrong state endpoint")
			}
			return response(200, `{"code":"000000","body":`+body+`}`), nil
		})
		state, e := c.ReadNTSPState(context.Background(), testVIN)
		if e != nil || state.Values["vin"] != testVIN || state.Values["electricitySurplus"] != "42" || state.FetchedAt.IsZero() || calls != 1 {
			t.Fatal("state return contract", e)
		}
	}
	for _, body := range []string{`{"vin":"wrong"}`, `{}`, `[]`, `null`} {
		calls := 0
		c := explicitReadClient(t, func(*http.Request) (*http.Response, error) {
			calls++
			return response(200, `{"code":"000000","body":`+body+`}`), nil
		})
		if _, e := c.ReadNTSPState(context.Background(), testVIN); e == nil || calls != 1 {
			t.Fatal("unbound state accepted")
		}
	}
}
func TestExplicitNTSPReadPreservesServiceErrors(t *testing.T) {
	calls := 0
	c := explicitReadClient(t, func(*http.Request) (*http.Response, error) {
		calls++
		return response(200, `{"code":"A_FIXTURE_DENIED","message":"fixture denial"}`), nil
	})
	_, e := c.ReadNTSPState(context.Background(), testVIN)
	var business *BusinessError
	if !errors.As(e, &business) || business.Code != "A_FIXTURE_DENIED" || business.ServerMessage != "fixture denial" || calls != 1 {
		t.Fatal("business error changed or retried", e)
	}
}
