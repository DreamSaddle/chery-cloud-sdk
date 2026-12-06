package cherysdk

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const qqBase = "https://qq-app.mychery.com"
const qqImagePath = "/iapp/user/generateValidateCode"
const qqSMSPath = "/iapp/user/sms/send/withImage"
const qqLoginPath = "/iapp/user/loginWithBody2"

func qqEncrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	key, _ := base64.StdEncoding.DecodeString("nikj4liDc4IWcEpxphgq6A==")
	iv, _ := base64.StdEncoding.DecodeString("vnSIJRf1/meurpKBZZcddA==")
	data, e := cbcEncrypt([]byte(value), key, iv)
	return base64.StdEncoding.EncodeToString(data), e
}
func qqSafe(value string) bool {
	if !utf8.ValidString(value) || strings.TrimSpace(value) == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func qqPhone(phone string) error {
	if !regexp.MustCompile(`^[0-9]{11}$`).MatchString(phone) {
		return fmt.Errorf("expected an 11-digit mobile number")
	}
	return nil
}
func qqSign(body map[string]any, device, timestamp, nonce string) string {
	p := map[string]any{"device-id": device, "timestamp": timestamp, "nonce": nonce}
	for k, v := range body {
		p[k] = v
	}
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+text(p[k]))
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + "&key=2ae4aaf29c920987e3b8a82a635e3cf96b4bf9115fd510fc8439735d66a5ed40"))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}
func qqRandom() (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return hex.EncodeToString(b), nil
}
func (c *Client) qqRequest(ctx context.Context, path string, body map[string]any) (map[string]any, error) {
	return c.qqRequestMode(ctx, path, body, false)
}
func (c *Client) qqRequestMode(ctx context.Context, path string, body map[string]any, accountGet bool) (map[string]any, error) {
	if !qqSafe(c.session.DeviceID) {
		return nil, fmt.Errorf("invalid local device ID")
	}
	n, e := qqRandom()
	if e != nil {
		return nil, e
	}
	trace, e := qqRandom()
	if e != nil {
		return nil, e
	}
	n = n[:10]
	stamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	h := map[string]string{"Content-Type": "application/json", "Accept": "application/json", "device-id": c.session.DeviceID, "timestamp": stamp, "nonce": n, "sign": qqSign(body, c.session.DeviceID, stamp, n), "url": path, "app-brand": "QQ", "TENANT-ID": "100001", "platform": "7", "app-v": "1.0.11", "firstRegisterPlatform": "APP", "Accept-Language": "zh_CN", "channel": "", "dev-model": "CheryVehicleSDK", "brand": "generic", "manufacturer": "generic", "Time-Zone": "Asia/Shanghai", "tlogTraceId": trace}
	b, e := compact(body)
	if e != nil {
		return nil, e
	}
	method := "POST"
	if accountGet {
		token, ok := c.session.App["accessToken"].(string)
		if !ok || !qqSafe(token) {
			return nil, fmt.Errorf("QQ account login required")
		}
		h["Authorization2"] = token
		method = "GET"
		b = nil
	}
	v, e := c.request(ctx, method, qqBase+path, h, b)
	if e != nil {
		return nil, e
	}
	if text(v["code"]) != "0" {
		return nil, &BusinessError{Code: text(v["code"]), Operation: path, ServerMessage: responseMessage(v)}
	}
	return v, nil
}

// QQVehicles reads QQ account records with vinCode. Shared accounts may return an empty list.
func (c *Client) QQVehicles(ctx context.Context) ([]map[string]any, error) {
	v, e := c.qqRequestMode(ctx, "/iapp/appUserCar/v2/myCarList", map[string]any{}, true)
	if e != nil {
		return nil, e
	}
	rows, ok := v["data"].([]any)
	if !ok {
		return nil, fmt.Errorf("invalid QQ vehicle list")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, value := range rows {
		row, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid QQ vehicle record")
		}
		vin, ok := row["vinCode"].(string)
		if !ok || !explicitNTSPVIN.MatchString(vin) {
			return nil, fmt.Errorf("invalid QQ vehicle VIN")
		}
		out = append(out, row)
	}
	return out, nil
}

// QQImageChallenge requests a manually solved QQ image challenge without reusing account credentials.
func (c *Client) QQImageChallenge(ctx context.Context, phone string) (string, error) {
	if e := qqPhone(phone); e != nil {
		return "", e
	}
	p, e := qqEncrypt(phone)
	if e != nil {
		return "", e
	}
	v, e := c.qqRequest(ctx, qqImagePath, map[string]any{"phone": p, "smsType": 3})
	if e != nil {
		return "", e
	}
	d, _ := v["data"].(map[string]any)
	s, ok := d["imageBase64"].(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("QQ image response missing imageBase64")
	}
	return s, nil
}

// SendQQSMS sends one code request using the manually entered image answer.
func (c *Client) SendQQSMS(ctx context.Context, phone, imageCode string) error {
	if e := qqPhone(phone); e != nil {
		return e
	}
	if !qqSafe(imageCode) || utf8.RuneCountInString(imageCode) > 32 {
		return fmt.Errorf("enter the image challenge manually")
	}
	p, e := qqEncrypt(phone)
	if e != nil {
		return e
	}
	_, e = c.qqRequest(ctx, qqSMSPath, map[string]any{"phone": p, "type": 3, "imageCode": imageCode})
	return e
}

// LoginQQSMS replaces the local session only after a successful QQ login and cache save.
func (c *Client) LoginQQSMS(ctx context.Context, phone, code string) error {
	if e := qqPhone(phone); e != nil {
		return e
	}
	if !regexp.MustCompile(`^[0-9]{4,8}$`).MatchString(code) {
		return fmt.Errorf("expected a numeric SMS verification code")
	}
	p, e := qqEncrypt(phone)
	if e != nil {
		return e
	}
	otp, e := qqEncrypt(code)
	if e != nil {
		return e
	}
	v, e := c.qqRequest(ctx, qqLoginPath, map[string]any{"account": p, "code": otp, "loginType": "1"})
	if e != nil {
		return e
	}
	d, _ := v["data"].(map[string]any)
	token, ok := d["token"].(string)
	if !ok || !qqSafe(token) {
		return fmt.Errorf("QQ login response missing valid token")
	}
	app := map[string]any{"accessToken": token}
	if expiry := d["tokenExpireTime"]; expiry != nil {
		app["expireAt"] = expiry
	}
	next := Session{Version: 1, Phone: phone, DeviceID: c.session.DeviceID, App: app, SDK: map[string]any{}}
	if e = c.store.Save(next); e != nil {
		return e
	}
	c.session = next
	c.controlCredential = ""
	c.stsp = stspSession{}
	return nil
}
