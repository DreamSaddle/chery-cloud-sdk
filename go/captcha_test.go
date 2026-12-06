package cherysdk

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type captchaHTTP struct {
	body string
	n    int
	t    *testing.T
}

func (h *captchaHTTP) Do(r *http.Request) (*http.Response, error) {
	h.n++
	b, _ := io.ReadAll(r.Body)
	if string(b) != "{}" || r.Header.Get("Authorization") != "Bearer synthetic" {
		h.t.Fatal("helper request leaked or missing authentication")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(h.body))}, nil
}
func TestCaptchaHelper(t *testing.T) {
	h := &captchaHTTP{`{"status":200,"data":{"platform":4,"ticket":"synthetic-ticket","randstr":"synthetic"}}`, 0, t}
	s, e := NewCaptchaSolver("https://helper.example", "synthetic", h)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := s.Solve(context.Background(), "10000000000")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = ticket.Consume("10000000001"); e == nil {
		t.Fatal("phone binding")
	}
	p, e := ticket.Consume("10000000000")
	if e != nil || p["scene"] != "nc_register_h5" {
		t.Fatal("proof")
	}
	if _, e = ticket.Consume("10000000000"); e == nil {
		t.Fatal("one use")
	}
	if h.n != 1 {
		t.Fatal("retry")
	}
	ticket, e = s.Solve(context.Background(), "10000000000")
	if e != nil {
		t.Fatal(e)
	}
	ticket.deadline = time.Now().Add(-time.Second)
	if _, e = ticket.Consume("10000000000"); e == nil {
		t.Fatal("expiry")
	}
	for _, u := range []string{"http://helper.example", "https://u@helper.example", "https://helper.example?q=x", "https://helper.example/#x"} {
		if _, e := NewCaptchaSolver(u, "synthetic", h); e == nil {
			t.Fatal("URL", u)
		}
	}
	h.body = `{"status":200,"data":{"platform":true,"ticket":"synthetic","randstr":"synthetic"}}`
	if _, e := s.Solve(context.Background(), "10000000000"); e == nil {
		t.Fatal("boolean platform")
	}
}
