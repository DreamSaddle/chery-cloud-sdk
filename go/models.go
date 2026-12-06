package cherysdk

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type Session struct {
	Version  int            `json:"version"`
	Phone    string         `json:"phone"`
	DeviceID string         `json:"device_id"`
	App      map[string]any `json:"app"`
	SDK      map[string]any `json:"sdk"`
}

func (Session) String() string   { return "Session([redacted])" }
func (Session) GoString() string { return "Session([redacted])" }
func text(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func expired(v any) bool {
	if v == nil {
		return false
	}
	s := text(v)
	f, e := strconv.ParseFloat(s, 64)
	if e != nil {
		t, e := time.Parse(time.RFC3339, s)
		if e != nil {
			return false
		}
		f = float64(t.Unix())
	}
	if f > 1e11 {
		f /= 1000
	}
	return f <= float64(time.Now().Unix()+30)
}
func filtered(m map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}
func cleanSession(s Session) Session {
	s.Version = 1
	s.App = filtered(s.App, "accessToken", "refreshToken", "expireAt", "refreshExpireAt")
	s.SDK = filtered(s.SDK, "sdk_token", "sdk_token_expire", "sdk_refresh_token", "sdk_refresh_token_expire", "userId", "dtspUserId", "stspUserId", "appSecret")
	return s
}

type Ticket struct {
	Platform int    `json:"platform,omitempty"`
	VIN      string `json:"vin"`
	Seq      string `json:"seq"`
	Action   string `json:"action"`
	Accepted bool   `json:"accepted"`
}

func (t Ticket) String() string {
	return fmt.Sprintf("Ticket(action=%s, accepted=%v)", t.Action, t.Accepted)
}
func (t Ticket) GoString() string { return t.String() }

type Result struct {
	Message    string `json:"message"`
	Status     string `json:"status"`
	ResultCode string `json:"result_code"`
	ResultTime string `json:"result_time"`
	Reasons    []any  `json:"reasons,omitempty"`
}

func (r Result) Succeeded() bool { return r.Status == "success" }

type VehicleState struct {
	Values    map[string]any
	FetchedAt time.Time
}

func (s VehicleState) DataTime() string { return text(s.Values["time"]) }
func (s VehicleState) SafeValues(includeLocation bool) map[string]any {
	out := map[string]any{}
	for k, v := range s.Values {
		if k == "vin" || (!includeLocation && (k == "lat" || k == "lon")) {
			continue
		}
		out[k] = v
	}
	return out
}
func (s VehicleState) Summary() map[string]any {
	v := s.Values
	door := map[string]string{"0": "locked", "1": "unlocked"}[text(v["doorLock"])]
	if door == "" {
		door = "unknown"
	}
	engine := map[string]string{"0": "off", "1": "on"}[text(v["engineState"])]
	if engine == "" {
		engine = "unknown"
	}
	air := map[string]string{"0": "on", "1": "off"}[text(v["airState"])]
	if air == "" {
		air = "unknown"
	}
	return map[string]any{"data_time": s.DataTime(), "door_lock": door, "engine": engine, "air": air, "odometer": v["odometer"], "fuel_percent": v["oilSurplus"], "remaining_range": v["mileageSurplus"], "battery_percent": energyScalar(s.Energy().BatteryPercent), "electric_range": energyScalar(s.Energy().ElectricRange)}
}
func (s VehicleState) MarshalJSON() ([]byte, error) { return json.Marshal(s.SafeValues(false)) }

type BusinessError struct {
	Code, Operation string
	ServerMessage   string
}

func (e *BusinessError) Error() string { return e.Operation + ": business code " + e.Code }

type HTTPError struct{ Status int }

func (e *HTTPError) Error() string { return fmt.Sprintf("HTTP status %d", e.Status) }

type CommandUncertainError struct{ Ticket Ticket }

func (e *CommandUncertainError) Error() string {
	return "command delivery uncertain; query original ticket instead of automatically resubmitting"
}

type CommandTimeoutError struct{ Ticket Ticket }

func (e *CommandTimeoutError) Error() string {
	return "no matching final receipt before deadline; physical state unknown"
}
