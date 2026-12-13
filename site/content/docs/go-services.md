---
title: Services and types of the kasapi Go package
linkTitle: Services and types
weight: 100
description: Every service of the kasapi Go client with its methods, the KAS API actions behind them, the identifier of each object and the fields that surprise.
---

Each service of the kasapi client covers one kind of object at all-inkl.com. Signatures and fields stand on
[pkg.go.dev](https://pkg.go.dev/github.com/johnnycube/kasapi). This page lists what each service does, how an object is
identified, and what the signature does not tell.

| Service | Methods | KAS actions |
|---|---|---|
| `DNS` | `List`, `Get`, `Find`, `Create`, `Ensure`, `Update`, `Delete` | `get/add/update/delete_dns_settings` |
| `Domains` | `List`, `Get`, `Update` | `get_domains`, `update_domain` |
| `Subdomains` | `List`, `Get`, `Create`, `Update`, `UpdatePath`, `Delete` | `get/add/update/delete_subdomain` |
| `TLS` | `Get`, `Update` | `update_ssl` |
| `Mail` | mailboxes, forwards and filters, see below | `*_mailaccount`, `*_mailforward`, `*_mailstandardfilter` |
| `FTP` | `List`, `Get`, `Create`, `Update`, `UpdatePassword`, `Delete` | `get/add/update/delete_ftpuser` |
| `Databases` | `List`, `Get`, `Create`, `Update`, `UpdatePassword`, `Delete` | `get/add/update/delete_database` |
| `Cronjobs` | `List`, `Get`, `Create`, `Update`, `Delete` | `get/add/update/delete_cronjob` |
| `DDNS` | `List`, `Get`, `Create`, `Update`, `UpdatePassword`, `Delete` | `get/add/update/delete_ddnsuser` |
| `MailingLists` | `List`, `Get`, `Create`, `Update`, `Delete` | `get_mailinglists`, `add/update/delete_mailinglist` |
| `DirectoryProtection` | `List`, `Get`, `Create`, `Update`, `Delete` | `get/add/update/delete_directoryprotection` |
| `Samba` | `List`, `Get`, `Create`, `Update`, `UpdatePassword`, `Delete` | `get_sambausers`, `add/update/delete_sambauser` |
| `Accounts` | subaccounts and the account itself, see below | `*_account`, `*_accountsettings`, `get_accountresources`, `update_superusersettings`, `get_server_information` |
| `Statistics` | `Space`, `SpaceUsage`, `Traffic` | `get_space`, `get_space_usage`, `get_traffic` |

## DNS

`DNSRecord.ID` identifies a record. `Type` is fixed when the record is created. `Aux` is the priority of an MX record.
`Changeable` and `Deletable` are false for the records KAS keeps for itself. `Find` compares the name exactly, with `""`
as the apex, and treats an empty type or data as "any".

When KAS does not answer a `Create` with an ID, the method looks for the new record in the zone. If several records are
identical it returns an error with their IDs instead of a guess.

## Domains, Subdomains and TLS

The host name identifies a host. Writes take `HostSettings`: `Path`, `RedirectStatus` (0, 301, 302 or 307),
`PHPVersion` and `Active`. With a redirect, `Path` is the target. `Active` is for updates only; creating a subdomain
with it is an error.

`HostTLS` is what KAS reports about the certificate, and `LetsEncrypt()` says whether it is the free one from the panel.
`TLSUpdate` is a change. `TLS.Update` checks that certificate and key are a pair and that the certificate names the host
before it sends them.

## Mail

| Object | Methods | Identified by |
|---|---|---|
| mailbox | `ListAccounts`, `GetAccount`, `CreateAccount`, `DeleteAccount` | login, such as `m0123456` |
| its settings | `UpdatePassword`, `UpdateCopyAddresses`, `UpdateSenderAliases`, `UpdateResponder`, `UpdateState`, `UpdateAllowNets`, `UpdateWebmailAutologin` | |
| forward | `ListForwards`, `GetForward`, `CreateForward`, `UpdateForward`, `DeleteForward` | source address |
| spam filter | `AvailableFilters`, `SetFilters`, `DeleteFilters` | login of the mailbox |

Each mailbox setting is one call and therefore one pause. A forward takes one to ten targets. The start and the end of
a `Responder` are set together or not at all.

## FTP, Databases, DDNS and Samba

KAS assigns the login, which identifies the object. All four need a comment. `DatabaseUpdate.AllowedHosts` set to an
empty list closes access from outside. `DDNSUser.TargetIP` is the first address; afterwards the router sets it. The
zone and label of a DDNS user are fixed.

## Cronjobs

A `Cronjob` requests a URL, without protocol, on a schedule of five fields. An empty field is sent as `*`. KAS takes the
user and the password of HTTP basic auth together, so to change the password set `CronjobUpdate.HTTPUser` to the stored
user as well.

## DirectoryProtection

Path and user together identify an entry. `Update` sends realm and password, because KAS requires both. A user name
cannot contain a colon.

## MailingLists

KAS makes the name of a list from its address: `announce@example.org` becomes `announce-example-org`. Only `Get` returns
subscribers, allowed senders and the Majordomo configuration. This is the one service that has not worked against a live
account; see [KAS quirks](/docs/kas-quirks#mailing-lists).

## Accounts

`List`, `Get`, `Create`, `Update`, `UpdatePassword`, `UpdateSSH` and `Delete` manage subaccounts. `Settings`,
`UpdateSettings`, `UpdateOwnPassword`, `Resources` and `ServerInfo` are about the account that is logged in. After
`UpdateOwnPassword` the client uses the new password.

`AccountChange.Limits` sends the limits that are in the map and no others. Only a main account may call `UpdateSSH`.

## Statistics

`Space` reports kilobytes, `SpaceUsage` and `Traffic` report bytes. `Calculated` is the time KAS measured.
