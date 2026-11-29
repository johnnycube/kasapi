// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

package kasapi

import (
	"fmt"
	"log/slog"
)

// Config and Client hold the account password, and a Client the session
// token. The methods below render both with the secrets masked, so a Config or
// Client passed to fmt or log/slog does not leak them. The OTP callback and
// the HTTP client are left out: neither has a useful printed form.

const redacted = "[redacted]"

// mask hides a secret; an unset one stays visibly empty.
func mask(secret string) string {
	if secret == "" {
		return ""
	}
	return redacted
}

// String renders the configuration with the password masked.
func (c Config) String() string {
	return fmt.Sprintf("{Login:%s Password:%s AuthType:%s OTP:%t SessionLifetime:%d UserAgent:%s APIEndpoint:%s AuthEndpoint:%s}",
		c.Login, mask(c.Password), c.AuthType, c.OTP != nil, c.SessionLifetime, c.UserAgent, c.APIEndpoint, c.AuthEndpoint)
}

// GoString renders the configuration for %#v with the password masked.
func (c Config) GoString() string {
	return fmt.Sprintf("kasapi.Config{Login:%q, Password:%q, AuthType:%q, OTP:%t, SessionLifetime:%d, UserAgent:%q, APIEndpoint:%q, AuthEndpoint:%q}",
		c.Login, mask(c.Password), c.AuthType, c.OTP != nil, c.SessionLifetime, c.UserAgent, c.APIEndpoint, c.AuthEndpoint)
}

// LogValue renders the configuration for log/slog with the password masked.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("login", c.Login),
		slog.String("password", mask(c.Password)),
		slog.String("auth_type", string(c.AuthType)),
		slog.Bool("otp", c.OTP != nil),
		slog.Int("session_lifetime", c.SessionLifetime),
		slog.String("user_agent", c.UserAgent),
		slog.String("api_endpoint", c.APIEndpoint),
		slog.String("auth_endpoint", c.AuthEndpoint),
	)
}

// String renders the client by its configuration; password and session token
// stay hidden. It reads neither the session nor the password, which
// UpdateOwnPassword may change concurrently, so it never waits for a call.
func (c *Client) String() string {
	if c == nil {
		return "kasapi.Client(nil)"
	}
	return "kasapi.Client" + c.printable().String()
}

// GoString renders the client for %#v like String.
func (c *Client) GoString() string { return c.String() }

// LogValue renders the client for log/slog by its configuration.
func (c *Client) LogValue() slog.Value {
	if c == nil {
		return slog.StringValue("kasapi.Client(nil)")
	}
	return c.printable().LogValue()
}

// printable copies the immutable part of the configuration; New requires a
// password, so it is always shown as set.
func (c *Client) printable() Config {
	return Config{
		Login: c.cfg.Login, Password: redacted, AuthType: c.cfg.AuthType, OTP: c.cfg.OTP,
		SessionLifetime: c.cfg.SessionLifetime, UserAgent: c.cfg.UserAgent,
		APIEndpoint: c.cfg.APIEndpoint, AuthEndpoint: c.cfg.AuthEndpoint,
	}
}
