package cherysdk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// CaptchaSolver calls an explicitly configured private HTTPS helper, never sending a phone or app token.
type CaptchaSolver struct {
	endpoint, token string
	http            HTTPDoer
}
type CaptchaTicket struct {
	mu       sync.Mutex
	phone    string
	proof    map[string]any
	deadline time.Time
}

func (t *CaptchaTicket) String() string { return "CaptchaTicket([redacted])" }
func (s *CaptchaSolver) String() string { return "CaptchaSolver([redacted])" }
func NewCaptchaSolver(base, token string, transport HTTPDoer) (*CaptchaSolver, error) {
	u, e := url.Parse(base)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(base, "?#") || strings.IndexFunc(base, unicode.IsSpace) >= 0 || token == "" {
		return nil, errors.New("invalid CAPTCHA helper settings")
	}
	if u.Port() != "" {
		p, err := strconv.Atoi(u.Port())
		if err != nil || p < 1 || p > 65535 {
			return nil, errors.New("invalid CAPTCHA helper port")
		}
	}
	for _, c := range token {
		if c < 33 || c > 126 {
			return nil, errors.New("invalid helper token")
		}
	}
	if transport == nil {
		transport = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &CaptchaSolver{strings.TrimRight(base, "/") + "/v1/captcha/solve", token, transport}, nil
}
func captchaProof(p map[string]any) (map[string]any, error) {
	fail := errors.New("invalid CAPTCHA proof")
	if p == nil || p["platform"] != float64(4) {
		return nil, fail
	}
	for k, limit := range map[string]int{"ticket": 16384, "randstr": 1024} {
		v, ok := p[k].(string)
		if !ok || v == "" || len(v) > limit {
			return nil, fail
		}
		for _, c := range v {
			if c < 33 || c == 127 {
				return nil, fail
			}
		}
	}
	t := p["ticket"].(string)
	if strings.HasPrefix(t, "terror_") || strings.HasPrefix(t, "trerror_") {
		return nil, fail
	}
	for _, k := range []string{"ret", "errorCode"} {
		if v, ok := p[k]; ok && v != float64(0) {
			return nil, fail
		}
	}
	for k, v := range map[string]string{"appkey": "FFFF0000000001824788", "scene": "nc_register_h5"} {
		if x, ok := p[k]; ok && x != v {
			return nil, fail
		}
		p[k] = v
	}
	b, e := json.Marshal(p)
	if e != nil || len(b) > 32768 {
		return nil, fail
	}
	return p, nil
}
func (s *CaptchaSolver) Solve(ctx context.Context, phone string) (*CaptchaTicket, error) {
	if !regexp.MustCompile(`^[0-9]{11}$`).MatchString(phone) {
		return nil, errors.New("invalid phone")
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "POST", s.endpoint, strings.NewReader("{}"))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, e := s.http.Do(req)
	if e != nil {
		return nil, errors.New("CAPTCHA helper unavailable; not retried")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New("CAPTCHA helper rejected request")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if e != nil || len(b) > 65536 {
		return nil, errors.New("invalid CAPTCHA helper response")
	}
	var root struct {
		Status int            `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if json.Unmarshal(b, &root) != nil || root.Status != 200 {
		return nil, errors.New("invalid CAPTCHA helper response")
	}
	p, e := captchaProof(root.Data)
	if e != nil {
		return nil, e
	}
	return &CaptchaTicket{phone: phone, proof: p, deadline: start.Add(120 * time.Second)}, nil
}
func (t *CaptchaTicket) Consume(phone string) (map[string]any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if phone != t.phone || t.proof == nil || !time.Now().Before(t.deadline) {
		return nil, errors.New("CAPTCHA ticket expired, consumed or bound to another phone")
	}
	p := t.proof
	t.proof = nil
	return p, nil
}
func (c *Client) SendSMSCodeWithSolver(ctx context.Context, phone string, solver *CaptchaSolver) (any, error) {
	t, e := solver.Solve(ctx, phone)
	if e != nil {
		return nil, e
	}
	p, e := t.Consume(phone)
	if e != nil {
		return nil, e
	}
	return c.SendSMSCode(ctx, phone, p)
}

func (s *CaptchaSolver) GoString() string { return s.String() }
func (t *CaptchaTicket) GoString() string { return t.String() }
