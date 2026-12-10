package cherysdk

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestJetourSTSPSharedVectors(t *testing.T) {
	data, e := os.ReadFile("../protocol/jetour_stsp_vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	var root map[string]json.RawMessage
	json.Unmarshal(data, &root)
	var cases []map[string]any
	json.Unmarshal(root["crypto"], &cases)
	for _, v := range cases {
		if stspSign(v["fields"].(map[string]any), v["appSecret"].(string)) != v["signature"] {
			t.Fatal("shared sign")
		}
		digest := md5.Sum([]byte(v["aesKeyInput"].(string)))
		key := []byte(hex.EncodeToString(digest[:])[8:24])
		if hex.EncodeToString(key) != v["sessionKeyHex"] {
			t.Fatal("shared key")
		}
		cipher, e := stspAES([]byte(v["plainJson"].(string)), key, false)
		if e != nil || base64.StdEncoding.EncodeToString(cipher) != v["encryptedBody"] {
			t.Fatal("shared cipher", e)
		}
		clear, e := stspAES(cipher, key, true)
		if e != nil || string(clear) != v["plainJson"] {
			t.Fatal("shared decrypt", e)
		}
	}
	var state struct{ Input, Expected map[string]any }
	json.Unmarshal(root["state"], &state)
	got := JetourVehicleState(state.Input)
	for k, want := range state.Expected {
		if !reflect.DeepEqual(got[k], want) {
			t.Fatal("state field", k)
		}
	}
}

type jetourTestDoer func(*http.Request) (*http.Response, error)

func (f jetourTestDoer) Do(r *http.Request) (*http.Response, error) { return f(r) }

type jetourFixture struct {
	private              *rsa.PrivateKey
	config               JetourSTSPConfig
	token, device        string
	auths, lists, states int
	mode                 string
	lastAuth             map[string]any
}

func newJetourFixture(t *testing.T) (*JetourSTSPClient, *jetourFixture) {
	t.Helper()
	priv, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	der, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	f := &jetourFixture{private: priv, token: "fixture-token", device: "fixture-device", config: JetourSTSPConfig{BaseURL: "https://jetour.invalid", AppID: "fixture-app", AppSecret: "fixture-secret", PublicKeyBase64: base64.StdEncoding.EncodeToString(der)}}
	httpDoer := jetourTestDoer(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.Host != "jetour.invalid" {
			t.Fatal("unexpected route")
		}
		for _, name := range []string{"tenantId", "channelCode", "channel_code", "X-BIZ-BRAND"} {
			if r.Header.Get(name) != "jetour" {
				t.Fatal("header", name)
			}
		}
		if r.Header.Get("Access_token") != f.token {
			t.Fatal("token binding")
		}
		var wire map[string]any
		if json.NewDecoder(r.Body).Decode(&wire) != nil {
			t.Fatal("wire JSON")
		}
		encrypted, _ := base64.StdEncoding.DecodeString(text(wire["body"]))
		sum := md5.Sum([]byte("fixture-aes-" + f.token))
		key := []byte(hex.EncodeToString(sum[:])[8:24])
		auth := r.URL.Path == jetourSTSPAuth
		var plain []byte
		if auth {
			f.auths++
			plain, e = rsa.DecryptPKCS1v15(rand.Reader, priv, encrypted)
		} else {
			plain, e = stspAES(encrypted, key, true)
		}
		if e != nil {
			t.Fatal("request cipher", e)
		}
		var body map[string]any
		json.Unmarshal(plain, &body)
		signature := wire["sign"]
		delete(wire, "sign")
		wire["body"] = string(plain)
		if signature != stspSign(wire, f.config.AppSecret) || wire["apiCode"] != r.URL.Path {
			t.Fatal("sign/path")
		}
		if f.mode == "business" {
			return response(200, `{"status":"FAILED","errorCode":"616","errorMessage":"denied"}`), nil
		}
		var value map[string]any
		switch r.URL.Path {
		case jetourSTSPAuth:
			f.lastAuth = body
			if body["userId"] != "" || body["phoneSn"] == "" || body["osType"] != "ANDROID" {
				t.Fatal("auth identity")
			}
			value = map[string]any{"userId": "user-" + f.token, "aesKey": "fixture-aes-" + f.token}
		case jetourSTSPVehicles:
			f.lists++
			if body["brandCode"] != "JETOUR" || body["userId"] != "user-"+f.token {
				t.Fatal("list body")
			}
			value = map[string]any{"bindDtos": []any{map[string]any{"vin": "LVVTEST0000000001", "modelCode": "bound"}}, "grantDtos": []any{map[string]any{"vin": "LVVTEST0000000001", "modelCode": "grant", "nickname": "shared-only"}, map[string]any{"vin": "LVVTEST0000000002"}}}
			if f.mode == "duplicate" {
				value["bindDtos"] = []any{map[string]any{"vin": "LVVTEST0000000001"}, map[string]any{"vin": "LVVTEST0000000001"}}
			}
		case jetourSTSPState:
			f.states++
			vin := body["vin"]
			if f.mode == "wrong-vin" {
				vin = "LVVTEST0000000003"
			}
			value = map[string]any{"vin": vin, "lockParameter": true, "unlockStatus": "1", "soc": nil, "trunkDoor": "2"}
		case jetourSTSPPermissions:
			value = map[string]any{"funs": []any{}, "modelCode": "fixture"}
		default:
			t.Fatal("unlisted endpoint")
		}
		if !auth && f.mode == "wrong-user" {
			value["userId"] = "unrelated-account"
		}
		clear, _ := json.Marshal(value)
		if auth {
			encrypted = stspSealRSA(t, priv, clear)
		} else {
			encrypted, e = stspAES(clear, key, false)
			if e != nil {
				t.Fatal(e)
			}
		}
		if f.mode == "bad-padding" {
			encrypted = make([]byte, 256)
		}
		route := r.URL.Path
		if f.mode == "prefixed" {
			route = "/jetour.mychery.com:86" + route
		}
		if f.mode == "wrong-route" {
			route = "/evil.invalid" + route
		}
		return response(200, fmt.Sprintf(`{"status":"SUCCEED","errorCode":200,"apiCode":%q,"body":%q}`, route, base64.StdEncoding.EncodeToString(encrypted))), nil
	})
	c, e := NewJetourSTSPClient(f.token, f.device, JetourSTSPOptions{Config: &f.config, HTTP: httpDoer})
	if e != nil {
		t.Fatal(e)
	}
	return c, f
}
func TestJetourSTSPReadFlowAndCredentials(t *testing.T) {
	c, f := newJetourFixture(t)
	ctx := context.Background()
	rows, e := c.Vehicles(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if len(rows) != 2 || rows[0]["modelCode"] != "bound" || !reflect.DeepEqual(rows[0]["jetourListSources"], []string{"bound", "granted"}) || !reflect.DeepEqual(rows[1]["jetourListSources"], []string{"granted"}) {
		t.Fatal("merged rows")
	}
	if _, exists := rows[0]["nickname"]; exists {
		t.Fatal("shared fields filled a bound record")
	}
	state, e := c.State(ctx, "LVVTEST0000000002")
	if e != nil || state.Values["doorLock"] != "0" || state.Values["electricitySurplus"] != nil {
		t.Fatal("shared state", e)
	}
	if _, e = c.Permissions(ctx, "LVVTEST0000000001"); e != nil || f.auths != 1 {
		t.Fatal("auth cache/permission", e)
	}
	hash := md5.Sum([]byte(f.device))
	if f.lastAuth["phoneSn"] != hex.EncodeToString(hash[:]) {
		t.Fatal("stable device hash")
	}
	f.token = "second-token"
	f.device = "second-device"
	if e = c.UpdateCredentials(f.token, f.device); e != nil {
		t.Fatal(e)
	}
	if _, e = c.State(ctx, "LVVTEST0000000001"); e != nil || f.auths != 2 {
		t.Fatal("credential cache invalidation", e)
	}
}

func TestJetourSTSPRejectsDuplicateGroupAndWrongAccount(t *testing.T) {
	c, f := newJetourFixture(t)
	f.mode = "duplicate"
	if _, e := c.Vehicles(context.Background()); e == nil {
		t.Fatal("duplicate group accepted")
	}
	f.mode = "wrong-user"
	if _, e := c.Vehicles(context.Background()); e == nil {
		t.Fatal("foreign account response accepted")
	}
	if f.states != 0 {
		t.Fatal("state requested after invalid list")
	}
}
func TestJetourSTSPRejectsCrossVINRoutesAndBusinessErrors(t *testing.T) {
	c, f := newJetourFixture(t)
	ctx := context.Background()
	if _, e := c.State(ctx, "LVVTEST0000000003"); e == nil || f.states != 0 {
		t.Fatal("unlisted VIN request")
	}
	f.mode = "wrong-vin"
	if _, e := c.State(ctx, "LVVTEST0000000001"); e == nil {
		t.Fatal("mismatched response VIN")
	}
	f.mode = "prefixed"
	if _, e := c.State(ctx, "LVVTEST0000000001"); e != nil {
		t.Fatal("known prefix", e)
	}
	f.mode = "wrong-route"
	if _, e := c.State(ctx, "LVVTEST0000000001"); e == nil {
		t.Fatal("foreign route")
	}
	f.mode = "business"
	before := f.lists
	if _, e := c.Vehicles(ctx); e == nil || f.lists != before {
		t.Fatal("business/retry")
	}
	if strings.Contains(fmt.Sprintf("%v", c), f.token) {
		t.Fatal("debug credential leak")
	}
}
func TestJetourSTSPMalformedAuthDoesNotCacheOrAllowControls(t *testing.T) {
	c, f := newJetourFixture(t)
	f.mode = "bad-padding"
	if _, e := c.Authenticate(context.Background()); e == nil {
		t.Fatal("bad RSA padding")
	}
	if c.userID != "" || len(c.key) != 0 {
		t.Fatal("invalid auth cached")
	}
	before := f.auths
	if _, e := c.request(context.Background(), "/app-vehicle/v1/appVehicle/remoteControl", map[string]any{}, nil); e == nil || f.auths != before {
		t.Fatal("control path accepted")
	}
}
