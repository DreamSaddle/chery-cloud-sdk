package cherysdk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestQQVectors(t *testing.T) {
	var f struct {
		Device                        string `json:"device_id"`
		Timestamp, Nonce, Phone, Code string
		ImageCode                     string                              `json:"image_code"`
		Encrypt                       []struct{ Plain, Encrypted string } `json:"encrypt_cases"`
		Requests                      []struct {
			Name, Path, Sign string
			Body             map[string]any
		}
	}
	b, _ := os.ReadFile("testdata/qq_login_vectors.json")
	if e := json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	for _, x := range f.Encrypt {
		got, e := qqEncrypt(x.Plain)
		if e != nil || got != x.Encrypted {
			t.Fatalf("encryption vector %q", x.Plain)
		}
	}
	for _, x := range f.Requests {
		if qqSign(x.Body, f.Device, f.Timestamp, f.Nonce) != x.Sign {
			t.Fatal("signature", x.Name)
		}
	}
	for _, x := range f.Requests {
		t.Run(x.Name, func(t *testing.T) {
			calls := 0
			c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.String() != qqBase+x.Path || r.Method != "POST" {
					t.Fatal("route")
				}
				for _, h := range []string{"Authorization", "Authorization2", "x-Rc-Pwd"} {
					if r.Header.Get(h) != "" {
						t.Fatal("leaked", h)
					}
				}
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				if !reflect.DeepEqual(body, x.Body) {
					t.Fatalf("body: %#v", body)
				}
				if r.Header.Get("sign") != qqSign(body, r.Header.Get("device-id"), r.Header.Get("timestamp"), r.Header.Get("nonce")) {
					t.Fatal("wire signature")
				}
				if r.Header.Get("app-v") != "1.0.11" || len(r.Header.Get("nonce")) != 10 || len(r.Header.Get("tlogTraceId")) != 32 {
					t.Fatal("headers")
				}
				return response(200, `{"code":0,"data":{"imageBase64":"fixture-image","token":"new-token","tokenExpireTime":123,"refreshToken":"not-stored"}}`), nil
			})
			oldID := c.session.DeviceID
			c.controlCredential = "old-control"
			var e error
			switch x.Name {
			case "image":
				var s string
				s, e = c.QQImageChallenge(context.Background(), f.Phone)
				if s != "fixture-image" {
					t.Fatal("image")
				}
			case "sms":
				e = c.SendQQSMS(context.Background(), f.Phone, f.ImageCode)
			case "login":
				e = c.LoginQQSMS(context.Background(), f.Phone, f.Code)
				if len(c.session.SDK) != 0 || c.controlCredential != "" || c.session.DeviceID != oldID || len(c.session.App) != 2 {
					t.Fatal("session reset")
				}
				cache, _ := c.store.Load()
				raw, _ := json.Marshal(cache)
				if strings.Contains(string(raw), f.Code) || strings.Contains(string(raw), "refreshToken") {
					t.Fatal("cache")
				}
			}
			if e != nil || calls != 1 {
				t.Fatal(e, calls)
			}
		})
	}
}
func TestQQFailureAndValidation(t *testing.T) {
	for _, body := range []string{`{"code":42,"msg":"image expired"}`, `{"code":0,"data":{"token":"bad\nheader"}}`, `{"code":0,"data":{"token":12}}`, `{"code":0,"data":{}}`, `[]`} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) { calls++; return response(200, body), nil })
		old, _ := json.Marshal(c.session)
		c.controlCredential = "keep"
		e := c.LoginQQSMS(context.Background(), "00000000000", "001234")
		now, _ := json.Marshal(c.session)
		if e == nil || string(old) != string(now) || c.controlCredential != "keep" || calls != 1 {
			t.Fatal("failed login changed session", e)
		}
		if strings.Contains(body, "42") {
			var be *BusinessError
			if !errors.As(e, &be) || be.Code != "42" || be.ServerMessage != "image expired" {
				t.Fatal("business error", e)
			}
		}
	}
	for _, fail := range []bool{false, true} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if fail {
				return nil, io.ErrUnexpectedEOF
			}
			return response(503, `{}`), nil
		})
		old := c.session
		if e := c.LoginQQSMS(context.Background(), "00000000000", "001234"); e == nil || calls != 1 || !reflect.DeepEqual(old, c.session) {
			t.Fatal("retry or mutation")
		}
	}
	c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
		t.Fatal("invalid input reached network")
		return nil, nil
	})
	for _, p := range []string{"0000000000", "00000000000\n", "０００００００００００"} {
		if _, e := c.QQImageChallenge(context.Background(), p); e == nil {
			t.Fatal("phone")
		}
	}
	for _, code := range []string{"123", "123456789", "1234\n", "１２３４"} {
		if e := c.LoginQQSMS(context.Background(), "00000000000", code); e == nil {
			t.Fatal("code")
		}
	}
	for _, image := range []string{"", " ", "a\n", strings.Repeat("中", 33), "a\x7f"} {
		if e := c.SendQQSMS(context.Background(), "00000000000", image); e == nil {
			t.Fatal("image")
		}
	}
	for _, device := range []string{"", "bad\r\n", "\x7f"} {
		c.session.DeviceID = device
		if _, e := c.QQImageChallenge(context.Background(), "00000000000"); e == nil {
			t.Fatal("device")
		}
	}
}

type qqFailStore struct {
	MemoryStore
	fail bool
}

func (s *qqFailStore) Save(v Session) error {
	if s.fail {
		return errors.New("cache unavailable")
	}
	return s.MemoryStore.Save(v)
}
func TestQQCacheFailureAndNoLegacyRefresh(t *testing.T) {
	store := &qqFailStore{}
	calls := 0
	c, e := NewClient(Options{Store: store, HTTP: fakeHTTP(func(r *http.Request) (*http.Response, error) {
		calls++
		return response(200, `{"code":0,"data":{"token":"new-token","refreshToken":"do-not-save"}}`), nil
	})})
	if e != nil {
		t.Fatal(e)
	}
	if e = c.ImportSession(Session{Version: 1, App: map[string]any{"accessToken": "old"}, SDK: map[string]any{"sdk_token": "old"}}); e != nil {
		t.Fatal(e)
	}
	old := c.session
	c.controlCredential = "keep"
	store.fail = true
	if e = c.LoginQQSMS(context.Background(), "00000000000", "001234"); e == nil || !reflect.DeepEqual(old, c.session) || c.controlCredential != "keep" {
		t.Fatal("cache failure mutated session")
	}
	store.fail = false
	if e = c.LoginQQSMS(context.Background(), "00000000000", "001234"); e != nil {
		t.Fatal(e)
	}
	if len(c.session.App) != 1 {
		t.Fatal("unexpected QQ app fields")
	}
	if e = c.RefreshAppToken(context.Background()); e == nil || calls != 2 {
		t.Fatal("QQ triggered old refresh")
	}
}
