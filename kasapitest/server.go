// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

// Package kasapitest provides an in-process fake of the KAS SOAP API for tests.
// KasAuth checks the credentials (sha1 or plain) and the one-time PIN and
// issues a session token; KasApi checks the token and hands each action to a
// Handler. Responses follow the layout of a real KAS response, request echo
// included.
//
// Point a client at it through the endpoints, no credentials needed:
//
//	srv := kasapitest.New(t, handler)
//	c, err := kasapi.New(kasapi.Config{
//		Login: "w0123456", Password: srv.Password,
//		APIEndpoint: srv.APIURL(), AuthEndpoint: srv.AuthURL(),
//	})
package kasapitest

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
)

// Handler returns the ReturnInfo XML fragment (apache Map / SOAP-ENC notation)
// for an action, or a non-empty fault code to send a SOAP fault instead.
type Handler func(action string, params map[string]any) (returnInfoXML, faultCode string)

// Server is a fake KAS API listening on a local httptest server.
type Server struct {
	*httptest.Server

	// Password is the plaintext password the server expects (default
	// "secret"); sha1 auth is verified against its digest.
	Password string
	// Token is the session token issued by KasAuth (default "session-token-1").
	Token string
	// OTP, when set, is the one-time PIN KasAuth requires as session_2fa.
	OTP string
	// FloodDelay is the KasFloodDelay every response reports (default "0.01").
	// Keep it above zero: the client reads "0" as no delay reported and
	// waits its 2 s default after every call.
	FloodDelay string

	AuthCalls atomic.Int64
	APICalls  atomic.Int64
	// SessionLifetime is the session_lifetime of the latest KasAuth request.
	SessionLifetime atomic.Int64

	handler Handler
}

var paramsRe = regexp.MustCompile(`(?s)<Params[^>]*>(.*?)</Params>`)

// New starts a fake KAS server; it is closed automatically via t.Cleanup.
func New(t testing.TB, handler Handler) *Server {
	s := &Server{Password: "secret", Token: "session-token-1", FloodDelay: "0.01", handler: handler}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// AuthURL returns the KasAuth endpoint of the fake server.
func (s *Server) AuthURL() string { return s.URL + "/KasAuth.php" }

// APIURL returns the KasApi endpoint of the fake server.
func (s *Server) APIURL() string { return s.URL + "/KasApi.php" }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	m := paramsRe.FindSubmatch(body)
	if m == nil {
		http.Error(w, "no Params", http.StatusBadRequest)
		return
	}

	var req map[string]any
	if err := json.Unmarshal([]byte(xmlUnescape(string(m[1]))), &req); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/xml; charset=utf-8")

	if strings.Contains(r.URL.Path, "KasAuth") {
		s.serveAuth(w, req)
		return
	}

	s.APICalls.Add(1)
	if req["kas_auth_data"] != s.Token {
		writeFault(w, "session_expired")
		return
	}

	action, _ := req["kas_action"].(string)
	params, _ := req["KasRequestParams"].(map[string]any)

	info, fault := s.handler(action, params)
	if fault != "" {
		writeFault(w, fault)
		return
	}
	// The layout of a real response: KAS echoes the request, parameters
	// included, and reports the flood delay inside Response.
	fmt.Fprint(w, Envelope(`<return>
  <item><key>Request</key><value>
    <item><key>KasRequestType</key><value>`+escape(action)+`</value></item>
    <item><key>KasRequestParams</key><value>`+paramItems(params)+`</value></item>
  </value></item>
  <item><key>Response</key><value>
    <item><key>KasFloodDelay</key><value>`+s.FloodDelay+`</value></item>
    <item><key>ReturnString</key><value>TRUE</value></item>
    <item><key>ReturnInfo</key><value>`+info+`</value></item>
  </value></item>
</return>`))
}

// paramItems renders the request parameters as an apache Map, escaped.
func paramItems(params map[string]any) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(MapItem(escape(k), escape(fmt.Sprint(params[k]))))
	}
	return b.String()
}

func escape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

// serveAuth answers a KasAuth request: it checks password and PIN and
// returns the token.
func (s *Server) serveAuth(w http.ResponseWriter, req map[string]any) {
	s.AuthCalls.Add(1)
	ok := false
	switch req["kas_auth_type"] {
	case "sha1":
		sum := sha1.Sum([]byte(s.Password))
		ok = req["kas_auth_data"] == hex.EncodeToString(sum[:])
	case "plain":
		ok = req["kas_auth_data"] == s.Password
	}
	if !ok {
		writeFault(w, "kas_login_incorrect")
		return
	}
	if s.OTP != "" && req["session_2fa"] != s.OTP {
		writeFault(w, "kas_2fa_incorrect")
		return
	}
	if lifetime, ok := req["session_lifetime"].(float64); ok {
		s.SessionLifetime.Store(int64(lifetime))
	}
	fmt.Fprint(w, Envelope(`<return xsi:type="xsd:string">`+s.Token+`</return>`))
}

// Envelope wraps inner XML in a minimal SOAP envelope. Server builds its
// responses with it; a test that serves raw responses from its own
// httptest.Server, such as a malformed or unusual one, can use it too.
func Envelope(inner string) string {
	return `<?xml version="1.0"?>
<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"
  xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
  xmlns:xsd="http://www.w3.org/2001/XMLSchema">
 <SOAP-ENV:Body><ns1:Response xmlns:ns1="urn:test">` + inner + `</ns1:Response></SOAP-ENV:Body>
</SOAP-ENV:Envelope>`
}

// writeFault writes a SOAP fault with the given symbolic code.
func writeFault(w http.ResponseWriter, code string) {
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprint(w, `<?xml version="1.0"?>
<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/">
 <SOAP-ENV:Body><SOAP-ENV:Fault>
  <faultcode>SOAP-ENV:Server</faultcode>
  <faultstring>`+escape(code)+`</faultstring>
 </SOAP-ENV:Fault></SOAP-ENV:Body>
</SOAP-ENV:Envelope>`)
}

// MapItem renders one <item><key>k</key><value>v</value></item> pair, the
// apache Map notation of a KAS response. Key and value are inserted verbatim,
// so a value may be nested XML such as further MapItem pairs. Text that can
// contain <, > or & must be escaped first, e.g. with xml.EscapeText.
func MapItem(key, value string) string {
	return "<item><key>" + key + "</key><value>" + value + "</value></item>"
}

func xmlUnescape(s string) string {
	r := strings.NewReplacer("&quot;", `"`, "&apos;", "'", "&lt;", "<", "&gt;", ">", "&#34;", `"`, "&#39;", "'", "&amp;", "&")
	return r.Replace(s)
}
