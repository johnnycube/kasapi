// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

package kasapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/johnnycube/kasapi/kasapitest"
)

func TestAPIError_Is(t *testing.T) {
	sentinels := []error{ErrNotFound, ErrZoneNotFound, ErrFloodProtection, ErrSession}
	for code, want := range map[string]error{
		"record_id_not_found":       ErrNotFound,
		"subdomain_doenst_exist":    ErrNotFound,
		"zone_not_found":            ErrZoneNotFound,
		"flood_protection":          ErrFloodProtection,
		"session_expired":           ErrSession,
		"session_token_invalid":     ErrSession,
		"kas_auth_data_incorrect":   ErrSession,
		"kas_login_incorrect":       nil,
		"email_domain_doesnt_exist": nil,
	} {
		err := fmt.Errorf("wrapped: %w", &APIError{Code: code})
		for _, s := range sentinels {
			if got := errors.Is(err, s); got != errors.Is(want, s) {
				t.Errorf("errors.Is(%s, %v) = %v", code, s, got)
			}
		}
	}
	if (&APIError{Code: "zone_not_found"}).Is(errors.New("kasapi: zone not found")) {
		t.Error("Is must compare against the sentinels, not their text")
	}
}

func TestExec_RawFaultsMatchSentinels(t *testing.T) {
	ctx := context.Background()
	c, _ := newFake(t, map[string]string{"get_dns_settings": "!zone_not_found"})
	_, err := c.Exec(ctx, "get_dns_settings", nil)
	if !errors.Is(err, ErrZoneNotFound) || errors.Is(err, ErrNotFound) {
		t.Fatalf("raw zone_not_found: %v", err)
	}
	// List passes the fault through; it still classifies.
	if _, err := c.DNS.List(ctx, "example.com"); !errors.Is(err, ErrZoneNotFound) || errors.Is(err, ErrNotFound) {
		t.Fatalf("List: %v", err)
	}
	// Get maps it explicitly; consumers must not drop state on it.
	if _, err := c.DNS.Get(ctx, "example.com", "1"); !errors.Is(err, ErrZoneNotFound) || errors.Is(err, ErrNotFound) {
		t.Fatalf("Get: %v", err)
	}

	// A rejected session that stays rejected after the one renewal.
	srv := kasapitest.New(t, func(string, map[string]any) (string, string) { return "", "session_token_invalid" })
	if _, err := newTestClient(t, srv).Exec(ctx, "x", nil); !errors.Is(err, ErrSession) {
		t.Fatalf("session fault: %v", err)
	}
}

func TestFloodDelay_AfterFaultAndHandshake(t *testing.T) {
	ctx := context.Background()
	srv := kasapitest.New(t, func(string, map[string]any) (string, string) { return "", "kas_error" })
	c := newTestClient(t, srv)
	if c.assumedDelay != 0 {
		t.Fatalf("a loopback endpoint must not assume a delay, got %v", c.assumedDelay)
	}
	c.assumedDelay = 300 * time.Millisecond

	// The handshake alone opens a window.
	before := time.Now()
	if err := c.ensureSessionLocked(ctx); err != nil {
		t.Fatalf("handshake: %v", err)
	}
	if d := c.notBefore.Sub(before); d < 250*time.Millisecond || d > time.Second {
		t.Fatalf("delay after handshake: %v", d)
	}

	// So does a fault, which reports no KasFloodDelay.
	c.notBefore = time.Time{}
	before = time.Now()
	if _, err := c.execLocked(ctx, "x", nil); err == nil {
		t.Fatal("expected fault")
	}
	if d := c.notBefore.Sub(before); d < 250*time.Millisecond || d > time.Second {
		t.Fatalf("delay after fault: %v", d)
	}

	// The next request waits for it.
	start := time.Now()
	if _, err := c.Exec(ctx, "x", nil); err == nil {
		t.Fatal("expected fault")
	}
	if time.Since(start) < 200*time.Millisecond {
		t.Fatalf("request after a fault did not wait: %v", time.Since(start))
	}

	// A success replaces the assumed delay with the reported one (0.01 s).
	ok := kasapitest.New(t, func(string, map[string]any) (string, string) { return "TRUE", "" })
	c = newTestClient(t, ok)
	c.assumedDelay = time.Hour
	c.token, c.tokenExp = ok.Token, time.Now().Add(time.Hour)
	if _, err := c.execLocked(ctx, "x", nil); err != nil {
		t.Fatalf("success: %v", err)
	}
	if d := time.Until(c.notBefore); d > time.Second {
		t.Fatalf("success must apply the reported delay, window is %v", d)
	}

	// The assumed delay never shortens a longer window.
	c.notBefore = time.Now().Add(time.Hour)
	c.assumedDelay = time.Millisecond
	c.applyAssumedDelayLocked()
	if time.Until(c.notBefore) < 59*time.Minute {
		t.Fatal("assumed delay shortened the window")
	}

	// Against the real endpoints the default applies.
	live, err := New(Config{Login: "w1", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if live.assumedDelay != defaultFloodDelay {
		t.Fatalf("assumed delay %v, want %v", live.assumedDelay, defaultFloodDelay)
	}
	if assumedDelayFor("http://127.0.0.1:1/x") != 0 || assumedDelayFor("http://localhost/x") != 0 ||
		assumedDelayFor(DefaultAPIEndpoint) != defaultFloodDelay || assumedDelayFor("://bad") != defaultFloodDelay {
		t.Fatal("assumedDelayFor misclassifies")
	}
}

func TestParseXMLTree_Depth(t *testing.T) {
	nest := func(n int) []byte {
		return []byte(strings.Repeat("<a>", n) + "x" + strings.Repeat("</a>", n))
	}
	if _, err := parseXMLTree(nest(maxXMLDepth)); err != nil {
		t.Fatalf("depth %d must parse: %v", maxXMLDepth, err)
	}
	if _, err := parseXMLTree(nest(maxXMLDepth + 1)); err == nil || !strings.Contains(err.Error(), "nesting") {
		t.Fatalf("depth %d must fail, got %v", maxXMLDepth+1, err)
	}
}
