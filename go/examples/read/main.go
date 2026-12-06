package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	sdk "github.com/q10283245/chery-cloud-sdk/go"
	"fmt"
	"os"
	"time"
)

func run() error {
	key, e := base64.StdEncoding.DecodeString(os.Getenv("CHERY_SESSION_KEY"))
	if e != nil {
		return fmt.Errorf("invalid base64 session key")
	}
	store, e := sdk.NewEncryptedFileStore(os.Getenv("CHERY_SESSION_FILE"), key)
	if e != nil {
		return e
	}
	c, e := sdk.NewClient(sdk.Options{Store: store})
	if e != nil {
		return e
	}
	ok, e := c.Restore()
	if e != nil {
		return e
	}
	if !ok {
		return fmt.Errorf("no session: use Login first")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cars, e := c.Vehicles(ctx)
	if e != nil {
		return e
	}
	vin := os.Getenv("CHERY_VIN")
	state, e := c.State(ctx, vin)
	if e != nil {
		return e
	}
	permissions, e := c.Permissions(ctx, vin)
	if e != nil {
		return e
	}
	n := 0
	if list, ok := permissions.([]any); ok {
		n = len(list)
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"vehicles": len(cars), "state_fields": len(state.Values), "permission_entries": n, "state": state.Summary()})
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
