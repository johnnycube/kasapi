---
title: Mailboxes, subdomains, databases and other hosting objects
linkTitle: Hosting objects
weight: 40
description: Create and change mailboxes, forwards, subdomains, MySQL databases, FTP users, cronjobs and dynamic DNS users at all-inkl.com with kascli commands.
---

Besides DNS records, kascli manages the objects of the hosting account. Every type has the same four verbs, `get`,
`create`, `update` and `delete`. `kascli api-resources` lists the types, and the
[reference](/docs/kascli-reference) all their flags.

An update changes only what its flags name. KAS assigns the login of a mailbox, a database, an FTP user and a dynamic
DNS user itself, and this login is the ID you use in `update` and `delete`.

## Mailboxes

```console
$ kascli create mailaccount --address alice@example.org
Password for the mailbox alice@example.org:
mailaccount/m0123457 created
```

An autoresponder for a holiday, limited to its dates:

```sh
kascli update mailaccount m0123456 \
  --responder on --responder-text "Back on Monday." \
  --responder-from 2026-12-24 --responder-until 2027-01-04
```

`--state receive-disabled` stops new mail while the owner can still fetch the old. `--allow-net` limits the addresses
that may open the mailbox. `kascli get mailfilters` lists the spam filters that `--filter` accepts, and `kascli delete
mailfilters m0123456` removes all of them from a mailbox.

## Forwards and aliases

```console
$ kascli create mailforward --source sales@example.org \
> --target alice@example.net
mailforward/sales@example.org created
```

A forward takes up to ten targets; repeat `--target`. KAS has no object for an alias. A second address that receives is
a forward, an address that a mailbox may send as is `--sender-alias` of the mailbox.

## Subdomains and domains

```console
$ kascli create subdomain --name blog --domain example.org \
> --path /blog/ --php 8.4
subdomain/blog.example.org created
```

Give `--php`. Without it the subdomain gets the default of KAS, which the API documentation states as PHP 7.1. With
`--redirect 301`, `--path` is the target address instead of a directory.

`kascli update domain example.org` has the same flags. A domain cannot be created or deleted this way, because the
action behind it can order one; see [raw actions](/docs/raw-actions#actions-without-a-command).

After a change KAS works on the host for a while and answers the next update with `in_progress`.

## Databases

```console
$ kascli create database --comment shop --allowed-host 192.0.2.7
Password for the database:
database/d0123457 created
```

The name of the database and its login are the same. Without `--allowed-host` nothing outside the hosting can connect.
`--allowed-host ""` on an update closes it again.

## FTP and network drive users

```console
$ kascli create ftpuser --path /logs/ --comment "log reader" \
> --write=false
Password for the FTP user:
ftpuser/f0123457 created
```

`kascli create sambauser --path /shared/ --comment "office"` creates a login for a network drive.

## Cronjobs

```console
$ kascli create cronjob --url example.org/cron.php --comment nightly \
> --hour 3 --minute 30
cronjob/325209 created
$ kascli get cronjobs
ID       SCHEDULE     URL                            ACTIVE   COMMENT
325209   30 3 * * *   https://example.org/cron.php   true     nightly
```

A cronjob at all-inkl.com requests an address. It does not run a command. The URL goes without its protocol; `--protocol
http` replaces the default `https`.

## Dynamic DNS

```console
$ kascli create ddnsuser --zone example.org --label home \
> --comment "at home" --target-ip 192.0.2.4
Password for the DDNS user:
ddnsuser/dyn0123456 created
```

This creates `home.example.org` with a first IPv4 address. Put the login and the password into the router, which sends
the later addresses. `--dual-stack` lets the name have an IPv6 address too.

## Storage, traffic and limits

```console
$ kascli get accountresources
RESOURCE       MAX         USED   FREE
domain         5           2      3
subdomain      unlimited   1      unlimited
mail_account   100         1      99
database       25          1      24
```

`kascli get space`, `kascli get spaceusage /example.org/` and `kascli get traffic --year 2026 --month 11` show what the
account uses. KAS measures at intervals, so these numbers are not from this minute.

## What has not been tried

DNS, mail, domains, subdomains, TLS, FTP, databases, cronjobs and dynamic DNS are in production use through the
Terraform provider and the cert-manager webhook, which use the same package. Creating subaccounts, directory
protections and network drive users has no such user. Mailing lists could not be created on the account they were tested
with; see [the fault `no_active_listen_owner_found`](/docs/troubleshooting#no_active_listen_owner_found).
