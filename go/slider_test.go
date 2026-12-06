package cherysdk

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSliderVectors(t *testing.T) {
	b, _ := os.ReadFile("testdata/slider_vectors.json")
	var v struct {
		Phone string
		Cases []struct{ Name, Message, Source, Result string }
	}
	if e := json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	for _, c := range v.Cases {
		t.Run(c.Name, func(t *testing.T) {
			s, _ := NewSliderSession(v.Phone)
			got, e := s.AcceptMessage(c.Message, c.Source)
			if c.Result == "error" {
				if e == nil {
					t.Fatal("accepted invalid")
				}
			} else if e != nil || got != c.Result {
				t.Fatalf("%s %v", got, e)
			}
		})
	}
}
func TestSliderOneUse(t *testing.T) {
	s, _ := NewSliderSession("10000000000")
	message := `{"method":"sliderCaptcha","data":{"platform":4,"ticket":"synthetic-ticket","randstr":"synthetic-randstr"}}`
	s.AcceptMessage(message, SliderPageURL)
	if _, e := s.Consume("10000000001"); e == nil {
		t.Fatal("wrong phone")
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := s.Consume("10000000000"); e == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal(wins.Load())
	}
	s, _ = NewSliderSession("10000000000")
	s.AcceptMessage(message, SliderPageURL)
	s.clock = func() time.Time { return time.Now().Add(time.Hour) }
	if _, e := s.Consume("10000000000"); e == nil {
		t.Fatal("expired accepted")
	}
}

func TestLightweightSlider(t *testing.T) {
	b, _ := os.ReadFile("testdata/slider_lightweight_vectors.json")
	var v struct {
		Phone                         string
		NativeSources, InvalidSources []string `json:"-"`
		LoopbackSource                string   `json:"loopback_source"`
	}
	json.Unmarshal(b, &v)
	var raw map[string]any
	json.Unmarshal(b, &raw)
	sources := raw["native_sources"].([]any)
	sources = append(sources, v.LoopbackSource)
	for _, entry := range sources {
		source := entry.(string)
		s, _ := NewSliderSession(v.Phone)
		page, e := s.PrepareLightweight(source)
		if e != nil {
			t.Fatal(e)
		}
		bootstrap := page["bootstrap_script"].(string)
		parts := strings.Split(bootstrap, "window.__CHERY_SLIDER_NONCE__=")
		var nonce string
		if e := json.Unmarshal([]byte(strings.TrimSuffix(parts[1], ";}")), &nonce); e != nil {
			t.Fatal(e)
		}
		msg, _ := json.Marshal(map[string]any{"method": "sliderCaptcha", "bridge_nonce": nonce, "data": raw["proof"]})
		if _, e := s.AcceptMessage(string(msg), SliderPageURL); e == nil {
			t.Fatal("wrong source accepted")
		}
		wrong := strings.Replace(string(msg), nonce, "wrong", 1)
		if _, e := s.AcceptMessage(wrong, source); e == nil {
			t.Fatal("wrong nonce")
		}
		if _, e := s.AcceptMessage(string(msg), source); e != nil {
			t.Fatal(e)
		}
		proof, e := s.Consume(v.Phone)
		if e != nil || proof["bridge_nonce"] != nil {
			t.Fatal("bad consume")
		}
		if _, e := s.Consume(v.Phone); e == nil {
			t.Fatal("replay")
		}
	}
	for _, source := range raw["invalid_sources"].([]any) {
		s, _ := NewSliderSession(v.Phone)
		if _, e := s.PrepareLightweight(source.(string)); e == nil {
			t.Fatal("invalid source", source)
		}
	}
}
