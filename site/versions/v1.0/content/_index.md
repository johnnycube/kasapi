---
title: kasapi
statement: A Go client and a command line for the KAS API of all-inkl.com
lead: >-
  List and change the DNS records, mailboxes, subdomains, databases and certificates of an all-inkl account from a
  shell, a script or a Go program. `kascli` is the command, `kasapi` is the package behind it.
actions:
  - { text: Install kascli, link: /docs/install }
  - { text: Use the Go client, link: /docs/go-client }
record: web
---

## First listing

```sh
go install github.com/johnnycube/kasapi/cmd/kascli@latest
kascli config set-context main --login w0123456 --current
kascli get domains
```

kascli asks for the password of the KAS login and prints the domains of the account:

```text
Password for w0123456:
NAME          PATH
example.org   /example.org/
example.net   /example.net/
```

If the answer is `kas_auth_type_disabled`, the account refuses the SHA1 login that kascli uses. Switch the context to
the other type with `kascli config set-context main --auth-type plain` and run the command again.

There are also [archives without a Go toolchain](/docs/install) for Linux, macOS and Windows, and three ways to
[keep the password out of the shell history](/docs/authentication).

## The same from Go

```go
client, err := kasapi.New(kasapi.Config{
	Login:    os.Getenv("KAS_LOGIN"),
	Password: os.Getenv("KAS_PASSWORD"),
})
if err != nil {
	return err
}
records, err := client.DNS.List(ctx, "example.org")
```

The package needs the Go standard library and nothing else. It logs in, renews the session, waits out the
[flood protection](/docs/flood-protection) of the API and turns its faults into [Go errors](/docs/errors).

## What it does not do

- It keeps no state and shows no plan. For that, use the [Terraform provider](https://allinkl.johanneskueber.com/terraform/).
- It cannot request a Let's Encrypt certificate. The API has no call for it; kascli can
  [install one that you bring](/docs/tls).
- It has no command to order, move or delete a domain. Those actions run only as [raw calls](/docs/raw-actions).
- It is not fast. The API enforces a pause after every call, and one account gets one call at a time.
