---
title: Errors of the kasapi Go package
linkTitle: Errors
weight: 120
description: How kasapi reports KAS API faults in Go, with APIError and its code, ErrNotFound, ErrZoneNotFound, ErrFloodProtection and ErrSession, and which code means what.
---

A fault of the KAS API is an `*kasapi.APIError` in Go, and its `Code` is the code KAS sent. Four sentinels group the
codes that a program wants to tell apart:

```go
records, err := client.DNS.List(ctx, "example.com")
switch {
case errors.Is(err, kasapi.ErrZoneNotFound):
	// Wrong zone or wrong account. Says nothing about the records.
case errors.Is(err, kasapi.ErrFloodProtection):
	// Still too many calls after three repetitions. Try later.
case err != nil:
	var fault *kasapi.APIError
	if errors.As(err, &fault) {
		log.Printf("KAS says %s", fault.Code)
	}
	return err
}
```

The text of this error is `listing DNS records for "example.com": kasapi: zone_not_found`: the operation, then the
fault. Compare with `errors.Is` and `errors.As`, not with the text, which can change in any release.

## The sentinels

| Sentinel | Meaning | Codes |
|---|---|---|
| `ErrNotFound` | the object does not exist | listed below |
| `ErrZoneNotFound` | KAS has no such zone for this login | `zone_not_found` |
| `ErrFloodProtection` | the repetitions are used up | `flood_protection` |
| `ErrSession` | the API rejected a new session too | `session_expired`, `session_token_invalid`, `kas_auth_data_incorrect` |

`errors.Is` gives the same result for an error of `Exec` and for an error of a service method.

`ErrZoneNotFound` is not an `ErrNotFound` on purpose. A program that forgets an object on `ErrNotFound` would otherwise
forget all records of a zone because somebody entered the wrong login.

## Codes that mean ErrNotFound

| Object | Codes |
|---|---|
| DNS record | `record_id_not_found` |
| domain | `domain_not_found_in_kas` |
| subdomain | `subdomain_not_found_in_kas`, `subdomain_not_found`, `subdomain_doesnt_exist`, `subdomain_doenst_exist` |
| mailbox | `mail_login_not_found`, `mailaccount_not_found`, `login_not_found` |
| mail forward | `mail_forward_not_found`, `mail_forward_not_found_in_kas` |
| FTP user | `ftp_login_not_found` |
| database | `database_login_not_found` |
| cronjob | `cronjob_not_found`, `cronjob_id_not_found` |
| dynamic DNS user | `dyndns_login_not_found` |
| mailing list | `mailinglist_not_found` |
| network drive user | `samba_login_not_found` |
| subaccount | `account_login_not_found` |

A fault about something else that is missing stays an `*APIError`. `email_domain_doesnt_exist` is an example: the domain
of a new mailbox is missing, not the mailbox.

## Codes that are no error

`nothing_to_do` means that an update changed nothing. The `Update` methods return `nil` for it. `empty_list` means that
there are no objects, and the `List` methods return an empty list. `Exec` passes both on as they are.

## Errors that never reached the API

kasapi checks arguments before it sends them. These errors begin with `kasapi:` and are not an `*APIError`:

```text
kasapi: redirect status must be 0, 301, 302 or 307, got 303
kasapi: certificate and key must be set together
```
