---
title: Quirks of the KAS API that kasapi handles
linkTitle: KAS quirks
weight: 140
description: Where the KAS API of all-inkl.com differs from its documentation or from what you expect, collected from the kasapi source for writers of other clients.
---

kasapi contains a number of workarounds for the KAS API. This page collects them, for readers of the source and for
people who call the API from another language. It describes what the code does and what its comments record.

## Sessions and limits

- The login is a separate SOAP service, `KasAuth`. It returns a token that every call to `KasApi` carries.
- The login answer names no flood delay, and neither does a fault. The API still refuses a call that follows too
  quickly.
- KAS mandates SHA1 for the hashed login. An account can refuse it with `kas_auth_type_disabled`.
- A session lasts 30000 seconds at most.

## Answers

- Every answer is a PHP structure in SOAP encoding. Numbers and flags arrive as strings.
- Flags are `Y` and `N` in most places, `TRUE` and `FALSE` or `j` and `n` in others.
- The answer repeats the request, passwords included. Do not write whole answers to a log.
- `get_*` actions return the passwords of mailboxes, FTP users, databases and others, and the private key of a
  certificate, in plain text.
- An empty list can be the fault `empty_list`, and an update without effect the fault `nothing_to_do`.

## Names that are spelled differently

| In the API | Expected |
|---|---|
| `record_deleteable` | deletable |
| `mail_adresses`, `mail_copy_adress` | addresses |
| `subdomain_doenst_exist`, beside `subdomain_doesnt_exist` | doesn't |
| `max_mail_list`, `max_databases` in answers | `max_mailinglist`, `max_database` in requests |
| `samba_password` in `add_sambauser` | `samba_new_password`, says the documentation |

## DNS

- `zone_host` needs the dot at the end: `example.org.`
- The type of a record cannot be changed. Delete the record and create it again.
- `add_dns_settings` may answer without the ID of the new record.
- There is no TTL.
- A missing zone is `zone_not_found`, also when the zone exists and belongs to another login.

## Hosts and certificates

- A subdomain without a PHP version gets 7.1, according to the documentation.
- `add_subdomain` has no flag for active. Create the subdomain, then update it.
- While KAS applies a change, the next update of the same host fails with `in_progress`.
- The certificate type `LE90D` is the Let's Encrypt certificate of the panel. `update_ssl` has no parameter that orders
  one.
- An empty HSTS age in an answer means off.

## Objects with a comment

FTP users, databases, cronjobs, dynamic DNS users and network drive users need a comment. KAS refuses one without.

## Mailing lists

`add_mailinglist` is documented with a name, a domain and a password. On the account it was tested with, KAS answered
every attempt with `no_active_listen_owner_found`, which the documentation does not mention. The service is in the
package, but no call that creates a list has worked so far.

## Open questions

These points are in the code as assumptions, because nobody has confirmed them on a live account:

- the parameter `session_2fa` in a login with two-factor authentication,
- whether the text of a TXT record comes back exactly as it was sent,
- how several SSH keys of an account are separated,
- the unit of `used_database_space`.

If you can confirm or correct one, please [open an issue](https://github.com/johnnycube/kasapi/issues).
