package cherysdk

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"testing"
)

func stspFixture(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	priv, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	pub, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	old := stspDefaults
	t.Cleanup(func() { stspDefaults = old })
	stspDefaults, _ = json.Marshal(stspConfig{Base: "https://stsp.invalid", AppID: "fixture", Secret: "secret", PublicKey: base64.StdEncoding.EncodeToString(pub), Brand: "chery"})
	return priv
}
func stspSealRSA(t *testing.T, priv *rsa.PrivateKey, plain []byte) []byte {
	t.Helper()
	var out []byte
	for len(plain) > 0 {
		n := 245
		if len(plain) < n {
			n = len(plain)
		}
		block := []byte{0, 1}
		for len(block) < 256-n-1 {
			block = append(block, 255)
		}
		block = append(block, 0)
		block = append(block, plain[:n]...)
		out = append(out, new(big.Int).Exp(new(big.Int).SetBytes(block), priv.D, priv.N).FillBytes(make([]byte, 256))...)
		plain = plain[n:]
	}
	return out
}
func TestSTSPPrimitives(t *testing.T) {
	priv := stspFixture(t)
	key := []byte("0123456789abcdef")
	plain := []byte(strings.Repeat("fixture-中文", 100))
	if _, e := stspEncryptRSA(plain, &priv.PublicKey); e == nil {
		t.Fatal("oversized RSA request accepted")
	}
	short := []byte(strings.Repeat("x", 245))
	encrypted, e := stspEncryptRSA(short, &priv.PublicKey)
	if e != nil {
		t.Fatal(e)
	}
	decrypted, e := rsa.DecryptPKCS1v15(rand.Reader, priv, encrypted)
	if e != nil || string(decrypted) != string(short) {
		t.Fatal("single RSA request")
	}
	if _, e = stspEncryptRSA(short, nil); e == nil {
		t.Fatal("nil RSA key accepted")
	}

	got, e := stspRecoverRSA(stspSealRSA(t, priv, plain), &priv.PublicKey)
	if e != nil || string(got) != string(plain) {
		t.Fatal("RSA public recovery")
	}
	if _, e = stspRecoverRSA(make([]byte, 256), &priv.PublicKey); e == nil {
		t.Fatal("bad RSA padding")
	}
	cipher, e := stspAES(plain, key, false)
	if e != nil {
		t.Fatal(e)
	}
	got, e = stspAES(cipher, key, true)
	if e != nil || string(got) != string(plain) {
		t.Fatal("AES")
	}
	if _, e = stspAES(make([]byte, 16), key, true); e == nil {
		t.Fatal("bad AES padding")
	}
	fields := map[string]any{"body": " {} ", "apiCode": "/read", "timestamp": "1", "appId": "id", "randomstr": "n", "transationid": "t"}
	sum := sha256.Sum256([]byte("apiCode=/read&appId=id&body={}&randomstr=n&timestamp=1&transationid=t&secretKey=secret"))
	if stspSign(fields, "secret") != strings.ToUpper(base64.StdEncoding.EncodeToString(sum[:])) {
		t.Fatal("signature")
	}
}
func TestSTSPReadRoutingCacheAndControls(t *testing.T) {
	priv := stspFixture(t)
	auths, reads := 0, 0
	wrong, fail := false, false
	aesSecret := "fixture-aes-secret"
	hash := md5.Sum([]byte(aesSecret))
	aesKey := []byte(hex.EncodeToString(hash[:])[8:24])
	token := "fixture-sdk"
	c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "car-manage/list") {
			return response(200, `{"status":200,"data":[{"vin":"`+testVIN+`","platform":2}]}`), nil
		}
		if r.URL.Host != "stsp.invalid" {
			t.Fatal("wrong route", r.URL)
		}
		var wire map[string]any
		json.NewDecoder(r.Body).Decode(&wire)
		raw, _ := base64.StdEncoding.DecodeString(text(wire["body"]))
		var plain []byte
		var e error
		auth := strings.HasSuffix(r.URL.Path, "sdkAuth")
		if auth {
			auths++
			plain, e = rsa.DecryptPKCS1v15(rand.Reader, priv, raw)
		} else {
			reads++
			plain, e = stspAES(raw, aesKey, true)
		}
		if e != nil {
			t.Fatal(e)
		}
		var body map[string]any
		json.Unmarshal(plain, &body)
		wire["body"] = string(plain)
		sign := wire["sign"]
		delete(wire, "sign")
		if sign != stspSign(wire, "secret") {
			t.Fatal("wire sign")
		}
		if len(text(wire["randomstr"])) != 32 || len(text(wire["transationid"])) != 29 {
			t.Fatal("metadata")
		}
		if r.Header.Get("Access_token") != token || r.Header.Get("channel_code") != "chery" || r.Header.Get("Authorization") != "" {
			t.Fatal("headers")
		}
		if fail {
			return response(200, `{"status":"FAILED","errorCode":"616","errorMessage":"failed","extMessage":"detail"}`), nil
		}
		var result map[string]any
		if auth {
			if body["userId"] != "stsp-user" || body["osType"] != "ANDROID" || body["phoneSn"] == "" {
				t.Fatal("auth identity")
			}
			result = map[string]any{"aesKey": aesSecret, "userId": "auth-user"}
		} else {
			if body["userId"] != "auth-user" || body["vin"] != testVIN {
				t.Fatal("read identity")
			}
			if strings.HasSuffix(r.URL.Path, "getVehFuns") {
				result = map[string]any{"funs": []any{map[string]any{"cmdId": "1", "cmdCode": "READ"}}, "modelCode": "synthetic"}
			} else {
				vin := testVIN
				if wrong {
					vin = "LVVTEST0000000002"
				}
				result = map[string]any{"vin": vin, "soc": 0, "electricEnduranceMileage": 123, "latitude": 31, "longitude": 121, "customRaw": "retained", "doorLock": "1", "trunkDoor": "2"}
			}
		}
		data, _ := json.Marshal(result)
		if auth {
			raw = stspSealRSA(t, priv, data)
		} else {
			raw, e = stspAES(data, aesKey, false)
			if e != nil {
				t.Fatal(e)
			}
		}
		return response(200, fmt.Sprintf(`{"status":"SUCCEED","errorCode":200,"body":%q}`, " \n\t"+base64.StdEncoding.EncodeToString(raw)+"\r\n")), nil
	})
	c.session.SDK["stspUserId"] = "stsp-user"
	ctx := context.Background()
	state, e := c.State(ctx, testVIN)
	if e != nil {
		t.Fatal(e)
	}
	if text(state.Values["electricitySurplus"]) != "0" || text(state.Values["electricitymileage"]) != "123" || state.Values["latitude"] != nil || state.Values["customRaw"] != "retained" {
		t.Fatal("normalization")
	}
	safe, _ := json.Marshal(state)
	if strings.Contains(string(safe), "lat") || strings.Contains(string(safe), "lon") {
		t.Fatal("location leak")
	}
	if _, e = c.Permissions(ctx, testVIN); e != nil || auths != 1 || reads != 2 {
		t.Fatal("permissions/cache", e, auths, reads)
	}
	c.session.SDK["sdk_token"] = "changed"
	token = "changed"
	if _, e = c.State(ctx, testVIN); e != nil || auths != 2 {
		t.Fatal("token binding", e)
	}
	before := reads
	if _, e = c.SubmitUnverified(ctx, testVIN, "find_car", map[string]any{"controlType": 4}, true); e == nil || reads != before {
		t.Fatal("platform2 control")
	}
	wrong = true
	if _, e = c.State(ctx, testVIN); e == nil {
		t.Fatal("VIN mismatch")
	}
	wrong = false
	fail = true
	before = reads
	_, e = c.State(ctx, testVIN)
	var business *BusinessError
	if !errors.As(e, &business) || business.Code != "616" || business.ServerMessage != "failed; detail" || reads != before+1 {
		t.Fatal("failure/retry", e)
	}
	cache, _ := c.store.Load()
	raw, _ := json.Marshal(cache)
	if strings.Contains(string(raw), aesSecret) || strings.Contains(string(raw), "auth-user") {
		t.Fatal("persisted STSP auth")
	}
	c.ClearSession()
	if c.stsp.binding != "" {
		t.Fatal("logout cache")
	}
}

func TestSTSPBase64AndEnums(t *testing.T) {
	decoded, e := stspDecodeBody(" \r\nZ m\t9v\n")
	if e != nil || string(decoded) != "foo" {
		t.Fatal("body whitespace")
	}
	for _, v := range []string{"Zm9v!", "Zm9v\v", "Zm9v=", "Zh=="} {
		if _, e := stspDecodeBody(v); e == nil {
			t.Fatal("invalid base64 accepted")
		}
	}
	for _, x := range []struct{ door, trunk, expectedDoor, expectedTrunk string }{{"1", "2", "0", "0"}, {"2", "1", "1", "1"}, {"0", "0", "0xFFFF", "0xFFFF"}} {
		v := stspState(map[string]any{"doorLock": x.door, "trunkDoor": x.trunk})
		if v["doorLock"] != x.expectedDoor || v["trunkDoor"] != x.expectedTrunk || v["stspRawDoorLock"] != x.door || v["stspRawTrunkDoor"] != x.trunk {
			t.Fatal("STSP enums")
		}
	}
}

func TestSTSPNilUserIdentity(t *testing.T) {
	c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
		t.Fatal("nil user identity reached network")
		return nil, nil
	})
	c.stsp = stspSession{binding: "old", userID: "old", key: []byte("0123456789abcdef")}
	c.session.SDK["stspUserId"] = nil
	if _, e := c.stspRead(context.Background(), "/app-vehicle/v1/appVehicle/getVehFuns", testVIN); e == nil || c.stsp.binding != "" {
		t.Fatal("nil user identity")
	}
}

func TestSTSPControlPayloadReceiptAndUncertainty(t *testing.T) {
	stspFixture(t)
	ctx := context.Background()
	key := []byte("0123456789abcdef")
	for _, action := range []string{"lock", "air-on", "air-off"} {
		t.Run(action, func(t *testing.T) {
			commands, results := 0, 0
			c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Path, "car-manage/list") {
					return response(200, `{"status":200,"data":[{"vin":"`+testVIN+`","platform":2}]}`), nil
				}
				var wire map[string]any
				json.NewDecoder(r.Body).Decode(&wire)
				raw, _ := stspDecodeBody(text(wire["body"]))
				plain, e := stspAES(raw, key, true)
				if e != nil {
					t.Fatal(e)
				}
				var body map[string]any
				json.Unmarshal(plain, &body)
				var value map[string]any
				if strings.HasSuffix(r.URL.Path, "remoteControl") {
					commands++
					if body["userId"] != "auth-user" || body["modelCode"] != "KX65EV" || body["pcode"] != "" || body["vin"] != testVIN {
						t.Fatal("control identity")
					}
					cmd := body["command"].(map[string]any)
					if action == "lock" {
						if cmd["code"] != "Fortification" || cmd["value"] != "0" {
							t.Fatal("lock")
						}
					} else {
						if cmd["code"] != "AutoAirConditioner" {
							t.Fatal("air code")
						}
						if action == "air-on" {
							ext := cmd["extCmd"].([]any)
							if cmd["value"] != float64(1) || len(ext) != 2 || ext[0].(map[string]any)["value"] != float64(24) {
								t.Fatal("air temp")
							}
						} else if cmd["value"] != float64(0) || cmd["extCmd"] != nil {
							t.Fatal("air off")
						}
					}
					value = map[string]any{"sendId": "fixture-send"}
				} else if strings.HasSuffix(r.URL.Path, "remote/result") {
					results++
					if body["sendId"] != "fixture-send" || body["userId"] != "auth-user" || body["vin"] != testVIN {
						t.Fatal("receipt body")
					}
					value = map[string]any{"sendId": "fixture-send", "status": "CMD_SUCCEED"}
				} else {
					t.Fatal("wrong control route", r.URL)
				}
				b, _ := compact(value)
				encrypted, _ := stspAES(b, key, false)
				return response(200, fmt.Sprintf(`{"status":"SUCCEED","errorCode":200,"body":%q}`, base64.StdEncoding.EncodeToString(encrypted))), nil
			})
			c.session.SDK["stspUserId"] = "stsp-user"
			binding, _ := json.Marshal([]string{"fixture-sdk", "stsp-user", c.session.DeviceID})
			c.stsp = stspSession{binding: string(binding), userID: "auth-user", key: key}
			var ticket Ticket
			var e error
			if action == "lock" {
				ticket, e = c.Lock(ctx, testVIN)
			} else {
				control := "1"
				if action == "air-off" {
					control = "0"
				}
				ticket, e = c.SubmitUnverified(ctx, testVIN, "air", map[string]any{"airType": "0", "airControlType": control, "temperature": "24", "times": "5"}, true)
			}
			if e != nil || ticket.Platform != 2 || !ticket.Accepted || ticket.Seq != "fixture-send" {
				t.Fatal("ticket", e, ticket)
			}
			result, e := c.CommandResult(ctx, ticket)
			if e != nil || result.Status != "success" || commands != 1 || results != 1 {
				t.Fatal("receipt", e, result)
			}
		})
	}
	for _, test := range []struct {
		http      int
		body      string
		transport bool
		uncertain bool
	}{{503, `{}`, false, true}, {400, `{}`, false, false}, {200, `{"status":"FAILED","errorCode":616}`, false, false}, {200, `{}`, false, true}, {200, ``, true, true}} {
		calls := 0
		c := explicitReadClient(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if test.transport {
				return nil, fmt.Errorf("transport lost")
			}
			return response(test.http, test.body), nil
		})
		c.session.SDK["stspUserId"] = "stsp-user"
		binding, _ := json.Marshal([]string{"fixture-sdk", "stsp-user", c.session.DeviceID})
		c.stsp = stspSession{binding: string(binding), userID: "auth-user", key: key}
		_, e := c.submitSTSP(ctx, map[string]any{"vin": testVIN}, "lock", map[string]any{"lockType": "0"})
		var uncertain *CommandUncertainError
		if e == nil || errors.As(e, &uncertain) != test.uncertain || calls != 1 {
			t.Fatal("uncertainty/retry", e, calls)
		}
	}
	for _, params := range []map[string]any{{"airType": "0", "airControlType": "1", "temperature": "24", "mSeatHeating": "0"}, {"airType": "1", "airControlType": "0"}, {"airType": "0", "airControlType": "1"}} {
		if _, e := stspCommand("air", params); e == nil {
			t.Fatal("unsupported cabin params")
		}
	}
	ticket := Ticket{VIN: testVIN, Seq: "fixture-send", Platform: 2}
	for _, x := range []struct{ send, status, want string }{{"fixture-send", "CMD_SUCCEED", "success"}, {"fixture-send", "CMD_START_SUCCEED", "success"}, {"fixture-send", "CMD_PROCESSING", "pending"}, {"fixture-send", "CMD_FAILED", "failed"}, {"other", "CMD_SUCCEED", "pending"}, {"fixture-send", "", "failed"}} {
		got := parseSTSPResult(map[string]any{"sendId": x.send, "status": x.status, "failedReason": "reason"}, ticket)
		if got.Status != x.want || x.want == "failed" && got.Message != "reason" {
			t.Fatal("result mapping", got)
		}
	}
}

func TestSTSPSendIDTypeIsStrict(t *testing.T) {
	if parseSTSPResult(map[string]any{"sendId": 123, "status": "CMD_SUCCEED"}, Ticket{VIN: testVIN, Seq: "123", Platform: 2}).Status != "pending" {
		t.Fatal("numeric sendId coerced")
	}
}

func TestSTSPAirTemperatureBounds(t *testing.T) {
	for _, temperature := range []string{"15.9", "32.1", "NaN", "Inf", ""} {
		if _, e := stspCommand("air", map[string]any{"airType": "0", "airControlType": "1", "temperature": temperature}); e == nil {
			t.Fatal("invalid STSP temperature accepted", temperature)
		}
	}
	for _, temperature := range []string{"16", "24.5", "32"} {
		if _, e := stspCommand("air", map[string]any{"airType": "0", "airControlType": "1", "temperature": temperature}); e != nil {
			t.Fatal(e)
		}
	}
}
