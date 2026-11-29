// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

package kasapi

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	cfg := Config{
		Login: "w0123456", Password: "hunter2", AuthType: AuthSHA1,
		OTP: func(context.Context) (string, error) { return "1", nil },
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c.token = "tok-secret"

	var logged bytes.Buffer
	slog.New(slog.NewTextHandler(&logged, nil)).Info("x", "cfg", cfg, "client", c)

	for name, out := range map[string]string{
		"%v cfg":     fmt.Sprintf("%v", cfg),
		"%+v cfg":    fmt.Sprintf("%+v", cfg),
		"%#v cfg":    fmt.Sprintf("%#v", cfg),
		"%v *cfg":    fmt.Sprintf("%v", &cfg),
		"%v client":  fmt.Sprintf("%v", c),
		"%+v client": fmt.Sprintf("%+v", c),
		"%#v client": fmt.Sprintf("%#v", c),
		"slog":       logged.String(),
	} {
		if strings.Contains(out, "hunter2") || strings.Contains(out, "tok-secret") {
			t.Errorf("%s leaks a secret: %s", name, out)
		}
		if !strings.Contains(out, "w0123456") || !strings.Contains(out, redacted) {
			t.Errorf("%s must show the login and the masked password: %s", name, out)
		}
	}

	if s := (Config{Login: "w1"}).String(); !strings.Contains(s, "Password: ") {
		t.Errorf("an unset password must print empty: %s", s)
	}
	var nilClient *Client
	if nilClient.String() != "kasapi.Client(nil)" || nilClient.LogValue().String() != "kasapi.Client(nil)" {
		t.Error("nil client")
	}
}
