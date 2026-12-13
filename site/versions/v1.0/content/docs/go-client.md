---
title: Use the kasapi Go client
linkTitle: Go client
weight: 90
description: Call the KAS API of all-inkl.com from Go with the kasapi package, from the first DNS listing to change structs, two-factor login, sessions and raw actions.
---

kasapi is a Go package for the KAS API of all-inkl.com. One `Client` stands for one KAS account. Its fields are the
services, such as `client.DNS` and `client.Mail`, and their methods are the actions.

## List the records of a zone

```sh
go get github.com/johnnycube/kasapi
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/johnnycube/kasapi"
)

func main() {
	client, err := kasapi.New(kasapi.Config{
		Login:    os.Getenv("KAS_LOGIN"),
		Password: os.Getenv("KAS_PASSWORD"),
	})
	if err != nil {
		log.Fatal(err)
	}

	records, err := client.DNS.List(context.Background(), "example.org")
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range records {
		fmt.Printf("%-16s %-6s %s\n", r.Name, r.Type, r.Data)
	}
}
```

`New` checks the configuration and sends nothing. The first call logs in, at the real API: the package reads no
environment variables by itself, neither `KAS_LOGIN` nor the `KAS_API_ENDPOINT` of kascli. For a zone with the usual records the
program prints:

```text
                 NS     ns5.kasserver.com.
                 NS     ns6.kasserver.com.
                 A      192.0.2.10
                 MX     mail.example.org.
www              CNAME  example.org.
```

## One client per account

Create one `Client` for an account and share it. It is safe for concurrent use and sends one request at a time, because
the API asks for a pause after every call. The pause, the session and the login belong to the `Client`. Two clients for
one account know nothing of each other's pause and run into `flood_protection`.

A call waits for its turn and for the pause. It stops waiting when its context ends, so pass a context with a deadline
that has room for both.

## Create a record once

`Create` always adds a record. `Ensure` first looks for one with the same name, type, data and priority and returns its
ID if there is one:

```go
id, err := client.DNS.Ensure(ctx, kasapi.DNSRecord{
	Zone: "example.org", Name: "_acme-challenge", Type: "TXT", Data: token,
})
```

That makes it the right call for an ACME challenge, where a retry would otherwise leave a second record. The look and
the creation are two calls. Another program that adds the same record in between still causes a duplicate.

## Change one setting

An `Update` method takes a struct of pointers and sends the fields that are set. Everything else keeps its value:

```go
// No more uploads; path, comment and the other permissions stay.
err = client.FTP.Update(ctx, "f0123456", kasapi.FTPUserUpdate{Write: new(false)})
```

KAS answers an update that changes nothing with a fault, `nothing_to_do`. The methods return `nil` for it.

A `Create` method sends the object as it is, zero values included. The zero value of `FTPUser` has no permissions, and
that of `Cronjob` is a job that is switched off:

```go
login, err := client.FTP.Create(ctx, kasapi.FTPUser{
	Path: "/logs/", Comment: "log reader", Read: true, List: true,
}, password)
```

## Two-factor authentication

`Config.OTP` is a function that returns a PIN. The client calls it at every login, also when a session has ended, so it
has to produce a new PIN each time:

```go
client, err := kasapi.New(kasapi.Config{
	Login:    login,
	Password: password,
	OTP: func(ctx context.Context) (string, error) {
		return askForPIN(ctx)
	},
})
```

## Configuration

| Field | Default | Meaning |
|---|---|---|
| `Login`, `Password` | | the KAS login; both are required |
| `AuthType` | `AuthSHA1` | `AuthPlain` for an account that answers with `kas_auth_type_disabled` |
| `OTP` | | source of the one-time PIN |
| `SessionLifetime` | 1800 | seconds after the last call, 1 to 30000 |
| `UserAgent` | `kasapi-go` | sent with every request |
| `HTTPClient` | see below | your own `*http.Client` |
| `APIEndpoint`, `AuthEndpoint` | the addresses of all-inkl.com | `https` only, except on the loopback interface |

The package ignores `KAS_API_ENDPOINT` and `KAS_AUTH_ENDPOINT`; it is kascli that reads them. To point your program at
another server, for a test, read them yourself and pass them on. An empty value means the address of all-inkl.com:

```go
client, err := kasapi.New(kasapi.Config{
	Login:        os.Getenv("KAS_LOGIN"),
	Password:     os.Getenv("KAS_PASSWORD"),
	APIEndpoint:  os.Getenv("KAS_API_ENDPOINT"),
	AuthEndpoint: os.Getenv("KAS_AUTH_ENDPOINT"),
})
```

The default HTTP client wants TLS 1.2 or newer, gives up after 60 seconds, uses the proxy of the environment and
follows no redirect, so the password does not reach another host. An `HTTPClient` of your own replaces all of that.

## Logging and secrets

`Config` and `Client` print with the password masked, under `fmt` and `log/slog`. The services do not map the passwords
and private keys that KAS returns in its lists. `Exec` does return them.

## End the session

`client.Logout(ctx)` ends the session at the API. The next call logs in again. Without `Logout` it ends by itself
when `SessionLifetime` has passed since the last call: KAS extends a session with every use.

## Actions without a method

`Exec` runs any action by its KAS name:

```go
ret, err := client.Exec(ctx, "get_softwareinstall", nil)
```

The result is the decoded answer: a list is `[]any`, a map `map[string]any`, and every scalar a `string`, numbers and
flags included. The services are built on the same method.

## Stability

The exported API of `kasapi` and `kasapitest` follows semantic versioning. The text of errors does not; compare them
with [`errors.Is` and `errors.As`](/docs/errors). The module supports the two newest Go releases. All types and methods
stand on [pkg.go.dev](https://pkg.go.dev/github.com/johnnycube/kasapi).
