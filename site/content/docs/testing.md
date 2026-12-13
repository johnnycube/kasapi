---
title: Test Go code against a fake KAS API with kasapitest
linkTitle: Testing with kasapitest
weight: 130
description: The kasapitest package starts a fake KAS API in a Go test, so code that uses kasapi runs without an all-inkl.com account. The same fake can serve kascli.
---

kasapitest is a package of the kasapi module. It starts a server on the loopback interface that answers like the KAS
API: with a login, session tokens, the flood delay and the SOAP layout of a real answer. A test needs no account and no
network.

## A complete test

```go
package dns

import (
	"context"
	"testing"

	"github.com/johnnycube/kasapi"
	"github.com/johnnycube/kasapi/kasapitest"
)

// mailHost is the code under test: it returns the host the mail of a zone goes to.
func mailHost(ctx context.Context, client *kasapi.Client, zone string) (string, error) {
	records, err := client.DNS.Find(ctx, zone, kasapi.DNSRecord{Type: "MX"})
	if err != nil || len(records) == 0 {
		return "", err
	}
	return records[0].Data, nil
}

func TestMailHost(t *testing.T) {
	srv := kasapitest.New(t, func(action string, params map[string]any) (string, string) {
		if action != "get_dns_settings" {
			t.Errorf("unexpected action %s", action)
		}
		if params["zone_host"] != "example.org." {
			return "", "zone_not_found"
		}
		record := kasapitest.MapItem("record_id", "1004") +
			kasapitest.MapItem("record_zone", "example.org") +
			kasapitest.MapItem("record_name", "") +
			kasapitest.MapItem("record_type", "MX") +
			kasapitest.MapItem("record_data", "mail.example.org.") +
			kasapitest.MapItem("record_aux", "10")
		return "<item>" + record + "</item>", ""
	})

	client, err := kasapi.New(kasapi.Config{
		Login:        "w0123456",
		Password:     srv.Password,
		APIEndpoint:  srv.APIURL(),
		AuthEndpoint: srv.AuthURL(),
	})
	if err != nil {
		t.Fatal(err)
	}

	host, err := mailHost(t.Context(), client, "example.org")
	if err != nil || host != "mail.example.org." {
		t.Errorf("mailHost = %q, %v", host, err)
	}
	if _, err := mailHost(t.Context(), client, "example.net"); err == nil {
		t.Error("mailHost of a foreign zone: no error")
	}
	if n := srv.AuthCalls.Load(); n != 1 {
		t.Errorf("logged in %d times, want once", n)
	}
}
```

```console
$ go test -v .
=== RUN   TestMailHost
--- PASS: TestMailHost (0.01s)
PASS
```

The handler gets the name of the action and its parameters. It returns the content of the answer as XML, or the code of
a fault. `MapItem` writes one pair of a key and a value; an `<item>` around several pairs is one entry of a list.

`MapItem` inserts key and value as they are, so that a value can hold further pairs. Escape a text with `<`, `>` or `&`
in it, such as a TXT record, with `xml.EscapeText` first.

## Settings of the server

| Field | Default | Meaning |
|---|---|---|
| `Password` | `secret` | the password the login accepts, plain or as SHA1 |
| `OTP` | none | a PIN the login asks for |
| `FloodDelay` | `0.01` | the pause in seconds that every answer names |
| `Token` | `session-token-1` | the session token |
| `AuthCalls`, `APICalls` | | how many logins and calls there were |
| `SessionLifetime` | | the lifetime the last login asked for |

Keep `FloodDelay` above zero. The client reads `0` as "unknown" and waits two seconds after every call.

## Keep a test away from the real API

`APIEndpoint` and `AuthEndpoint` in `Config` decide where the requests go. Set both. The login has an address of
its own, and an empty field stands for the one of all-inkl.com: a test that sets only `APIEndpoint` sends its login
there. `KAS_API_ENDPOINT` and `KAS_AUTH_ENDPOINT` have no effect on Go code that does not read them itself.

## Test faults

Return a fault code to see how your code deals with it:

```go
srv := kasapitest.New(t, func(string, map[string]any) (string, string) {
	return "", "record_id_not_found"
})
```

`errors.Is(err, kasapi.ErrNotFound)` is true for the result of `client.DNS.Get`. [Errors](/docs/errors) lists the codes.

## Run kascli against a fake

kascli reads two variables that point it at another server. It is kascli that reads them and not the package, so your
own program [has to pass them on](/docs/go-client#configuration). Over plain `http` it accepts addresses on the loopback
interface only:

```sh
export KAS_API_ENDPOINT=http://127.0.0.1:8080/KasApi.php
export KAS_AUTH_ENDPOINT=http://127.0.0.1:8080/KasAuth.php
```

`srv.APIURL()` and `srv.AuthURL()` return the two addresses of a `kasapitest` server. The command output in this
documentation comes from kascli {{< version >}} against such a server.
