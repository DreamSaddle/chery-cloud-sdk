package cherysdk

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCryptoVectors(t *testing.T) {
	b, _ := os.ReadFile("testdata/vectors.json")
	var v map[string]any
	if e := decode(b, &v); e != nil {
		t.Fatal(e)
	}
	a, e := appEncrypt(text(v["text"]), []byte(text(v["key"])), []byte(text(v["iv"])))
	if e != nil || a != v["app"] {
		t.Fatal("app vector")
	}
	p, e := passwordEncrypt("测试-password", text(v["key"]), text(v["iv"]))
	if e != nil || p != v["password"] {
		t.Fatal("password vector")
	}
	c, e := canonical(v["body"].(map[string]any))
	if e != nil || c != v["canonical"] {
		t.Fatalf("canonical %q", c)
	}
	s, e := sign(v["body"].(map[string]any), "synthetic-secret", "nonce", "123", "chery")
	if e != nil || s != v["sign"] {
		t.Fatal("signature vector")
	}
}
func TestEncryptedStore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s")
	s, _ := NewEncryptedFileStore(p, make([]byte, 32))
	v := Session{Version: 1, App: map[string]any{"accessToken": "synthetic", "password": "never-save"}}
	if e := s.Save(v); e != nil {
		t.Fatal(e)
	}
	loaded, e := s.Load()
	if e != nil || loaded.App["accessToken"] != "synthetic" || loaded.App["password"] != nil {
		t.Fatal("roundtrip")
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), "synthetic") {
		t.Fatal("plaintext")
	}
	b[len(b)-1] ^= 1
	os.WriteFile(p, b, 0600)
	if _, e = s.Load(); e == nil {
		t.Fatal("tamper accepted")
	}
}

type fakeHTTP func(*http.Request) (*http.Response, error)

func (f fakeHTTP) Do(r *http.Request) (*http.Response, error) { return f(r) }

const testVIN = "LAAAAAAAAAAAAAAAA"

func fakeClient(t *testing.T, command func(*http.Request) (*http.Response, error)) *Client {
	c, e := NewClient(Options{HTTP: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "car-manage/list") {
			return response(200, `{"status":200,"data":[{"vin":"`+testVIN+`","platform":0,"autMethod":"1,2","vehicleTypeId":"test"}]}`), nil
		}
		return command(r)
	})})
	if e != nil {
		t.Fatal(e)
	}
	e = c.ImportSession(Session{Version: 1, App: map[string]any{"accessToken": "synthetic"}, SDK: map[string]any{"sdk_token": "synthetic", "userId": "test"}})
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}
func TestCommandNeverRetries(t *testing.T) {
	for _, status := range []int{0, 503, 400, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			calls := 0
			c := fakeClient(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if !strings.HasSuffix(r.URL.Path, "lockControl") {
					t.Fatal("wrong endpoint")
				}
				b, _ := io.ReadAll(r.Body)
				if !strings.Contains(string(b), `"lockType":"0"`) {
					t.Fatal("wrong lockType")
				}
				if status == 0 {
					return nil, errors.New("connection lost")
				}
				return response(status, `{"code":"A00079"}`), nil
			})
			ticket, e := c.Lock(context.Background(), "")
			if calls != 1 {
				t.Fatal("retried command")
			}
			if status == 200 {
				if e != nil || !ticket.Accepted {
					t.Fatal("acceptance")
				}
			} else if status == 400 {
				var he *HTTPError
				if !errors.As(e, &he) {
					t.Fatal("4xx classification")
				}
			} else {
				var uncertain *CommandUncertainError
				if !errors.As(e, &uncertain) || uncertain.Ticket.Seq == "" {
					t.Fatal("lost uncertain ticket")
				}
			}
		})
	}
}
func TestReceiptMatching(t *testing.T) {
	ticket := Ticket{VIN: testVIN, Seq: "seq"}
	for _, tc := range []struct{ seq, code, asy, want string }{{"other", "5", "0", "pending"}, {"seq", "2", "1", "intermediate"}, {"seq", "2", "0", "success"}, {"seq", "5", "1", "success"}, {"seq", "3", "0", "failed"}} {
		r := parseResult(map[string]any{"content": map[string]any{"vin": testVIN, "data": map[string]any{"seq": tc.seq, "result": tc.code, "hasAsy": tc.asy}}}, ticket)
		if r.Status != tc.want {
			t.Fatal(tc, r)
		}
	}
}
func TestDefaultUnverifiedGuard(t *testing.T) {
	calls := 0
	c := fakeClient(t, func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
	if _, e := c.Unlock(context.Background(), "", false); e == nil || calls != 0 {
		t.Fatal("unguarded unlock")
	}
	if _, e := c.QueryNTSP(context.Background(), "/asc/v1/vc/lockControl", nil, ""); e == nil || calls != 0 {
		t.Fatal("unguarded read path")
	}
}
func TestStateVINMismatch(t *testing.T) {
	c := fakeClient(t, func(*http.Request) (*http.Response, error) {
		return response(200, `{"code":"000000","body":{"vin":"other"}}`), nil
	})
	if _, e := c.State(context.Background(), ""); e == nil {
		t.Fatal("VIN mismatch accepted")
	}
}
func TestApp401RefreshOnce(t *testing.T) {
	reads, refresh := 0, 0
	c, e := NewClient(Options{HTTP: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "refresh-token") {
			refresh++
			return response(200, `{"status":200,"data":{"accessToken":"new"}}`), nil
		}
		reads++
		return response(401, `{}`), nil
	})})
	if e != nil {
		t.Fatal(e)
	}
	c.ImportSession(Session{Version: 1, App: map[string]any{"accessToken": "old", "refreshToken": "refresh"}})
	_, e = c.Vehicles(context.Background())
	if e == nil || reads != 2 || refresh != 1 {
		t.Fatalf("refresh loop: reads=%d refresh=%d", reads, refresh)
	}
}
func TestCacheInterop(t *testing.T) {
	p := os.Getenv("CHERY_INTEROP_FILE")
	if p == "" {
		t.Skip("optional external interoperability fixture")
	}
	s, _ := NewEncryptedFileStore(p, make([]byte, 32))
	if os.Getenv("CHERY_INTEROP_WRITE") == "1" {
		if e := s.Save(Session{Version: 1, App: map[string]any{"accessToken": "synthetic"}}); e != nil {
			t.Fatal(e)
		}
	} else {
		v, e := s.Load()
		if e != nil || v == nil || v.App["accessToken"] != "synthetic" {
			t.Fatal("cross-language cache read")
		}
	}
}
func TestTypedControls(t *testing.T) {
	var bodies []map[string]any
	c := fakeClient(t, func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		var v map[string]any
		decode(b, &v)
		bodies = append(bodies, v)
		return response(200, `{"code":"A00079"}`), nil
	})
	ctx := context.Background()
	if _, e := c.StartEngine(ctx, "", 15); e != nil {
		t.Fatal(e)
	}
	if text(bodies[0]["times"]) != "15" || bodies[0]["controlType"] != "1" {
		t.Fatal("engine schema")
	}
	for _, mode := range []string{"open", "close", "vent"} {
		if _, e := c.ControlWindows(ctx, "", mode); e != nil {
			t.Fatal(e)
		}
	}
	if len(bodies) != 4 {
		t.Fatal("extra command")
	}
}
func TestControlValidation(t *testing.T) {
	c := fakeClient(t, func(*http.Request) (*http.Response, error) { t.Fatal("invalid control sent"); return nil, nil })
	ctx := context.Background()
	if _, e := c.StartEngine(ctx, "", 0); e == nil {
		t.Fatal("duration")
	}
	if _, e := c.ControlWindows(ctx, "", "invalid"); e == nil {
		t.Fatal("mode")
	}
	if _, e := c.StopEngine(ctx, "", false); e == nil {
		t.Fatal("opt in")
	}
	for _, tc := range []struct {
		action string
		p      map[string]any
	}{{"engine", map[string]any{"controlType": "1"}}, {"air", map[string]any{"airControlType": "1", "times": 15}}, {"front_windshield", map[string]any{"frontWindshieldHeat": "1"}}, {"sunroof", map[string]any{"controlType": "1"}}} {
		if e := validateRawControl(tc.action, tc.p); e == nil {
			t.Fatal(tc.action)
		}
	}
}
func TestBusinessMessage(t *testing.T) {
	c := fakeClient(t, func(*http.Request) (*http.Response, error) {
		return response(200, `{"code":"A08810","message":"synthetic diagnostic"}`), nil
	})
	_, e := c.StartEngine(context.Background(), "", 15)
	var b *BusinessError
	if !errors.As(e, &b) || b.ServerMessage != "synthetic diagnostic" || strings.Contains(b.Error(), "synthetic diagnostic") {
		t.Fatal("business message preservation")
	}
}

// Test-only envelope decoding verifies the actual wire fields rather than a mock app helper.
func smsPayload(t *testing.T, req *http.Request) map[string]any {
	t.Helper()
	raw, _ := io.ReadAll(req.Body)
	enc, e := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(raw), "-", "+"))
	if e != nil || len(enc) < 32 {
		t.Fatal("invalid envelope")
	}
	key, _ := base64.StdEncoding.DecodeString(DefaultConfig().AppBodyKey)
	block, e := aes.NewCipher(key)
	if e != nil {
		t.Fatal(e)
	}
	plain := make([]byte, len(enc)-16)
	cipher.NewCBCDecrypter(block, enc[:16]).CryptBlocks(plain, enc[16:])
	plain = plain[:len(plain)-int(plain[len(plain)-1])]
	var p map[string]any
	if e := json.Unmarshal(plain, &p); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestSMSLoginWire(t *testing.T) {
	calls := 0
	var device string
	h := fakeHTTP(func(req *http.Request) (*http.Response, error) {
		calls++
		p := smsPayload(t, req)
		if req.URL.Host != "uaa2c.chery.cn" {
			t.Fatal("wrong auth host")
		}
		if calls == 1 {
			if req.URL.Path != "/api/v1/common/mobile/sms" || p["template"] != "register_verification_code" || p["version"] != DefaultConfig().AppVersion {
				t.Fatal("SMS fields")
			}
			if _, ok := p["slideVerifyParam"].(map[string]any); !ok {
				t.Fatal("slider object")
			}
			return response(200, `{"status":200,"data":null}`), nil
		}
		if req.URL.Path != "/api/v1/uaa/mobile/mobile-code-login" || p["verificationCode"] != "001234" || p["deviceModel"] != "Google" || p["source"] != float64(20) || p["deviceId"] != device || len(p) != 6 {
			t.Fatal("SMS login fields")
		}
		return response(200, `{"status":200,"data":{"accessToken":"new-sms"}}`), nil
	})
	c, _ := NewClient(Options{HTTP: h})
	device = c.session.DeviceID
	c.session.SDK = map[string]any{"sdk_token": "old"}
	if _, e := c.SendSMSCode(context.Background(), "00000000000", map[string]any{"proof": "synthetic"}); e != nil {
		t.Fatal(e)
	}
	if e := c.LoginSMS(context.Background(), "00000000000", "001234"); e != nil {
		t.Fatal(e)
	}
	if calls != 2 || text(c.session.App["accessToken"]) != "new-sms" || len(c.session.SDK) != 0 {
		t.Fatal("SMS session")
	}
}
func TestSMSFailureAndValidation(t *testing.T) {
	calls := 0
	h := fakeHTTP(func(req *http.Request) (*http.Response, error) { calls++; return nil, fmt.Errorf("synthetic failure") })
	c, _ := NewClient(Options{HTTP: h})
	c.session.App = map[string]any{"accessToken": "old"}
	if _, e := c.SendSMSCode(context.Background(), "00000000000", nil); e == nil {
		t.Fatal("expected error")
	}
	if calls != 1 || text(c.session.App["accessToken"]) != "old" {
		t.Fatal("retried or changed session")
	}
	if e := c.LoginSMS(context.Background(), "bad", "001234"); e == nil {
		t.Fatal("phone validation")
	}
	if e := c.LoginSMS(context.Background(), "00000000000", "123"); e == nil {
		t.Fatal("code validation")
	}
	if calls != 1 {
		t.Fatal("invalid request sent")
	}
}
