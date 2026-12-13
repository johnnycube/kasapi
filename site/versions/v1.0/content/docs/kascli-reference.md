---
title: kascli command reference
linkTitle: kascli reference
weight: 80
description: Every kascli command with its flags, the resource types and their short names, the output formats and the environment variables, from the command's own help.
---

kascli has the verbs of kubectl: `get`, `create`, `update` and `delete` work on a resource type, `exec` runs any
action of the KAS API. The tables of the commands come from the `--help` of the command itself. Commands, flags and
output can change in any release of kasapi; semantic versioning covers the Go package only.

A default in a table of `kascli update` is not sent. An update changes the settings whose flags you give and no
others. `strings` marks a flag that takes several values, separated by commas or with the flag repeated.

## Output formats

`-o` or `--output` takes one of these:

| Format | What you get |
|---|---|
| `table` | the important columns; the default |
| `wide` | more columns where a type has them |
| `json`, `yaml` | a list of objects with every field |
| `name` | one `type/id` per line |

[Output and scripts](/docs/output) has examples, the exit status and what a script has to expect.

## Environment variables

| Variable | Meaning |
|---|---|
| `KASCONFIG` | path of the config file; default `~/.config/kasapi/config` |
| `KAS_LOGIN` | login, instead of the one in the context |
| `KAS_PASSWORD` | password, instead of the one in the context |
| `KAS_OTP` | one-time PIN for one login; `--otp` wins over it |
| `KAS_AUTH_TYPE` | `sha1` or `plain`, instead of the type in the context |
| `KAS_API_ENDPOINT`, `KAS_AUTH_ENDPOINT` | addresses of the API and of its login, for [tests against a fake](/docs/testing#run-kascli-against-a-fake) |

kascli reads them. The Go package does not.

<!-- kascli:begin, written by kascli-reference.py -->

## Flags of every command

| Flag | Meaning |
|---|---|
| `--context string` | name of the kasconfig context to use |
| `--no-headers` | omit table headers |
| `--otp string` | one-time PIN for accounts with two-factor authentication |
| `-o, --output string` | output format: table, wide, json, yaml, name |
| `--timeout duration` | overall request timeout (default 1m30s) |

## Resources and verbs

| Resource | Short name | Verbs |
|---|---|---|
| `accountresources` |  | get |
| `accounts` | `acc` | get, create, update, delete |
| `accountsettings` |  | get, update |
| `cronjobs` | `cj` | get, create, update, delete |
| `databases` | `db` | get, create, update, delete |
| `ddnsusers` | `ddns` | get, create, update, delete |
| `directoryprotections` | `dp` | get, create, update, delete |
| `dnsrecords` | `dns` | get, create, update, delete |
| `domains` | `do` | get, update |
| `ftpusers` | `ftp` | get, create, update, delete |
| `mailaccounts` | `ma` | get, create, update, delete |
| `mailfilters` | `mfi` | get |
| `mailforwards` | `mf` | get, create, update, delete |
| `mailinglists` | `ml` | get, create, update, delete |
| `sambausers` | `smb` | get, create, update, delete |
| `serverinfo` |  | get |
| `space` |  | get |
| `spaceusage` |  | get |
| `subdomains` | `sub` | get, create, update, delete |
| `tls` |  | get, update |
| `traffic` |  | get |

## kascli get

List resources; a name selects the host of tls, the list of mailinglists or the directory of spaceusage.

```
kascli get <resource> [name] [flags]
```

| Flag | Meaning |
|---|---|
| `--month int` | traffic: month 1-12 (default: current) |
| `--subaccounts` | space: show the subaccounts instead of the account |
| `--year int` | traffic: year (default: current) |
| `-z, --zone string` | DNS zone (required for dnsrecords) |

## kascli create

Create one resource.

```
kascli create <resource> [flags]
```

### kascli create account

Create a subaccount.

```
kascli create account [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the account |
| `--contact-mail string` | contact address of the account |
| `--directory-protection` | may protect directories (default true) |
| `--dns-settings` | may edit DNS records |
| `--domain string` | create the account with this domain, e.g. example.de |
| `--kas-access-forbidden` | may not log in to the KAS panel |
| `--limit stringToInt` | resource limits, e.g. subdomain=10,webspace=8192 (MB); names: account, domain, subdomain, webspace, mail_account, mail_forward, mailinglist, database, ftpuser, sambauser, cronjobs, wbk (default []) |
| `--log-age int` | days the access logs are kept, 1-999 |
| `--logging string` | access log: voll, kurz, ohneip or keine |
| `--password-stdin` | read the KAS password, then the FTP password, one per line from stdin |
| `--path string` | document root of the host |
| `--show-password` | the panel's show_password setting |
| `--software-install` | may use the software installer (default true) |
| `--statistics string` | language of the /usage statistics, or "0" for none |
| `--subdomain string` | create the account with this subdomain, e.g. forum.example.de |

### kascli create cronjob

Create a cronjob.

```
kascli create cronjob [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | run the job (default true) |
| `--comment string` | free text describing the job |
| `--day-of-month string` | day of month: 1-31 or `*` (default `*`) |
| `--day-of-week string` | day of week: 0-7 or `*` (Sunday is 0 or 7) (default `*`) |
| `--hour string` | hour: 0-23, `*` or `*/n` (default `*`) |
| `--http-password-stdin` | read the HTTP basic auth password from stdin |
| `--http-user string` | HTTP basic auth user |
| `--mail string` | address that receives the output of each run |
| `--mail-condition string` | no mail when the output contains this word |
| `--mail-subject string` | default or comment |
| `--minute string` | minute: 0-59, `*` or `*/n` (default `*`) |
| `--month string` | month (default `*`) |
| `--protocol string` | http or https (default "https") |
| `--url string` | address to request, without protocol, e.g. example.com/cron.php |

### kascli create database

Create a database.

```
kascli create database [flags]
```

| Flag | Meaning |
|---|---|
| `--allowed-host strings` | host allowed to connect from outside: IP or CIDR (repeatable) |
| `--comment string` | free text describing the database |
| `--password-stdin` | read the database password from stdin instead of asking for it |

### kascli create ddnsuser

Create a dynamic DNS user.

```
kascli create ddnsuser [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the user |
| `--dual-stack` | let the host carry an A and an AAAA record |
| `--label string` | host label inside the zone, e.g. home |
| `--password-stdin` | read the DDNS password from stdin instead of asking for it |
| `--target-ip string` | initial IPv4 address of the host |
| `-z, --zone string` | zone of the host, e.g. example.com |

### kascli create directoryprotection

Protect a directory with a login.

```
kascli create directoryprotection [flags]
```

| Flag | Meaning |
|---|---|
| `--auth-name string` | realm the login prompt shows |
| `--password-stdin` | read the password from stdin instead of asking for it |
| `--path string` | directory to protect, e.g. /example.com/admin/ |
| `--user string` | login name |

### kascli create dnsrecord

Create a DNS record.

```
kascli create dnsrecord [flags]
```

| Flag | Meaning |
|---|---|
| `--aux int` | auxiliary value, e.g. the MX priority |
| `--data string` | record data |
| `--name string` | record name relative to the zone; empty for the apex |
| `--type string` | record type: A, AAAA, CNAME, MX, TXT, ... |
| `-z, --zone string` | DNS zone, e.g. example.com |

### kascli create ftpuser

Create an FTP user.

```
kascli create ftpuser [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the login |
| `--list` | may list directories (default true) |
| `--password-stdin` | read the FTP password from stdin instead of asking for it |
| `--path string` | directory the login is confined to (default /) |
| `--read` | may download files (default true) |
| `--virus-scan` | scan uploads with ClamAV (default true) |
| `--write` | may upload, change and delete files (default true) |

### kascli create mailaccount

Create a mailbox.

```
kascli create mailaccount [flags]
```

| Flag | Meaning |
|---|---|
| `--address string` | mailbox address, local@domain |
| `--allow-net strings` | client allowed to access the mailbox: IP, CIDR or webmail (repeatable) |
| `--copy strings` | address that receives a copy of incoming mail (repeatable) |
| `--password-stdin` | read the mailbox password from stdin instead of asking for it |
| `--sender-alias strings` | address the mailbox may send as (repeatable) |

### kascli create mailforward

Create a mail forward.

```
kascli create mailforward [flags]
```

| Flag | Meaning |
|---|---|
| `--source string` | address to forward, local@domain |
| `--target strings` | address to forward to (repeatable, at most 10) |

### kascli create mailinglist

Create a mailing list.

```
kascli create mailinglist [flags]
```

| Flag | Meaning |
|---|---|
| `--address string` | address of the list, label@domain |
| `--password-stdin` | read the list password from stdin instead of asking for it |

### kascli create sambauser

Create a network drive user.

```
kascli create sambauser [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the user |
| `--password-stdin` | read the password from stdin instead of asking for it |
| `--path string` | directory the drive exposes |

### kascli create subdomain

Create a subdomain.

```
kascli create subdomain [flags]
```

| Flag | Meaning |
|---|---|
| `--domain string` | domain the label is added to, e.g. example.com |
| `--name string` | subdomain label, e.g. blog |
| `--path string` | document root, or the redirect target with `--redirect` |
| `--php string` | PHP version, e.g. 8.4 |
| `--redirect int` | redirect status: 0 (none), 301, 302 or 307 |

## kascli update

Change one resource; only the given flags are changed.

```
kascli update <resource> <id> [flags]
```

### kascli update account

Change a subaccount.

```
kascli update account <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the account |
| `--contact-mail string` | contact address of the account |
| `--directory-protection` | may protect directories (default true) |
| `--dns-settings` | may edit DNS records |
| `--kas-access-forbidden` | may not log in to the KAS panel |
| `--limit stringToInt` | resource limits, e.g. subdomain=10,webspace=8192 (MB); names: account, domain, subdomain, webspace, mail_account, mail_forward, mailinglist, database, ftpuser, sambauser, cronjobs, wbk (default []) |
| `--log-age int` | days the access logs are kept, 1-999 |
| `--logging string` | access log: voll, kurz, ohneip or keine |
| `--password-stdin` | read the new KAS password from stdin |
| `--show-password` | the panel's show_password setting |
| `--software-install` | may use the software installer (default true) |
| `--ssh-access` | allow SSH logins (main account only) |
| `--ssh-key strings` | public key allowed to log in (repeatable); replaces the keys, `--ssh-key ""` removes all |
| `--statistics string` | language of the /usage statistics, or "0" for none |

### kascli update accountsettings

Change the settings of the logged-in account.

```
kascli update accountsettings [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the account |
| `--contact-mail string` | contact address of the account |
| `--log-age int` | days the access logs are kept, 1-999 |
| `--logging string` | access log: voll, kurz, ohneip or keine |
| `--password-stdin` | read a new KAS password for the logged-in account from stdin |
| `--show-password` | the panel's show_password setting |
| `--statistics string` | language of the /usage statistics, or "0" for none |

### kascli update cronjob

Change a cronjob.

```
kascli update cronjob <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | run the job (default true) |
| `--comment string` | free text describing the job |
| `--day-of-month string` | day of month: 1-31 or `*` (default `*`) |
| `--day-of-week string` | day of week: 0-7 or `*` (Sunday is 0 or 7) (default `*`) |
| `--hour string` | hour: 0-23, `*` or `*/n` (default `*`) |
| `--http-password-stdin` | read the HTTP basic auth password from stdin |
| `--http-user string` | HTTP basic auth user |
| `--mail string` | address that receives the output of each run |
| `--mail-condition string` | no mail when the output contains this word |
| `--mail-subject string` | default or comment |
| `--minute string` | minute: 0-59, `*` or `*/n` (default `*`) |
| `--month string` | month (default `*`) |
| `--protocol string` | http or https (default "https") |
| `--url string` | address to request, without protocol, e.g. example.com/cron.php |

### kascli update database

Change a database.

```
kascli update database <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--allowed-host strings` | hosts allowed to connect from outside: IP or CIDR; `--allowed-host ""` closes external access |
| `--comment string` | free text describing the database |
| `--password-stdin` | read the new database password from stdin |

### kascli update ddnsuser

Change a dynamic DNS user.

```
kascli update ddnsuser <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the user |
| `--dual-stack` | let the host carry an A and an AAAA record |
| `--password-stdin` | read the new DDNS password from stdin |

### kascli update directoryprotection

Change realm and password of a directory login (id: `<path>:<user>`).

```
kascli update directoryprotection <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--auth-name string` | realm the login prompt shows |
| `--password-stdin` | read the password from stdin instead of asking for it |

### kascli update dnsrecord

Change name, data or aux of a DNS record.

```
kascli update dnsrecord <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--aux int` | auxiliary value, e.g. the MX priority |
| `--data string` | record data |
| `--name string` | record name relative to the zone |
| `-z, --zone string` | DNS zone of the record |

### kascli update domain

Change the host settings of a domain.

```
kascli update domain <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | serve the host (default true) |
| `--path string` | document root, or the redirect target with `--redirect` |
| `--php string` | PHP version, e.g. 8.4 |
| `--redirect int` | redirect status: 0 (none), 301, 302 or 307 |

### kascli update ftpuser

Change an FTP user.

```
kascli update ftpuser <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the login |
| `--list` | may list directories (default true) |
| `--password-stdin` | read the new FTP password from stdin |
| `--path string` | directory the login is confined to (default /) |
| `--read` | may download files (default true) |
| `--virus-scan` | scan uploads with ClamAV (default true) |
| `--write` | may upload, change and delete files (default true) |

### kascli update mailaccount

Change a mailbox.

```
kascli update mailaccount <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--allow-net strings` | clients allowed to access the mailbox: IP, CIDR or webmail; `--allow-net ""` lifts the restriction |
| `--copy strings` | addresses that receive a copy of incoming mail; `--copy ""` clears them |
| `--filter strings` | standard filters as name or name:action (see "kascli get mailfilters"); `--filter ""` removes them |
| `--password-stdin` | read the new mailbox password from stdin |
| `--responder string` | on or off |
| `--responder-from string` | start of the responder window, RFC 3339 or YYYY-MM-DD |
| `--responder-name string` | sender name shown on the reply |
| `--responder-text string` | reply text of the responder |
| `--responder-type string` | text or html |
| `--responder-until string` | end of the responder window, RFC 3339 or YYYY-MM-DD |
| `--sender-alias strings` | addresses the mailbox may send as; `--sender-alias ""` clears them |
| `--state string` | active, receive-disabled or forbidden |
| `--webmail-autologin` | let the KAS panel log into webmail without the mailbox password (default true) |

### kascli update mailforward

Replace the targets of a mail forward.

```
kascli update mailforward <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--target strings` | address to forward to (repeatable, at most 10) |

### kascli update mailinglist

Change a mailing list.

```
kascli update mailinglist <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | accept mail for the list (default true) |
| `--config string` | file with the complete Majordomo configuration |
| `--restrict-post strings` | address allowed to post (repeatable); `--restrict-post ""` lifts the restriction |
| `--subscriber strings` | subscriber address (repeatable); replaces the list, `--subscriber ""` removes all |

### kascli update sambauser

Change a network drive user.

```
kascli update sambauser <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--comment string` | free text describing the user |
| `--password-stdin` | read the new password from stdin |
| `--path string` | directory the drive exposes |

### kascli update subdomain

Change the host settings of a subdomain.

```
kascli update subdomain <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | serve the host (default true) |
| `--path string` | document root, or the redirect target with `--redirect` |
| `--php string` | PHP version, e.g. 8.4 |
| `--redirect int` | redirect status: 0 (none), 301, 302 or 307 |

### kascli update tls

Install a certificate on a domain or subdomain, or set its HTTPS redirect.

```
kascli update tls <id> [flags]
```

| Flag | Meaning |
|---|---|
| `--active` | serve the certificate (default true) |
| `--bundle string` | PEM file with the intermediate certificates |
| `--cert string` | PEM file with the certificate |
| `--csr string` | PEM file with the signing request |
| `--force-https` | redirect HTTP requests to HTTPS |
| `--hsts-max-age int` | HSTS max-age in seconds; -1 turns HSTS off (default -1) |
| `--key string` | PEM file with the private key |

## kascli delete

Delete one resource.

```
kascli delete <resource> <id> [flags]
```

## kascli exec

Run any raw KAS action; passwords and keys in the response are redacted (`--raw` shows them).

```
kascli exec <action> [key=value ...] [flags]
```

| Flag | Meaning |
|---|---|
| `--raw` | print the passwords and private keys KAS returns instead of REDACTED |

## kascli api-resources

List the resource types and the verbs each one supports.

```
kascli api-resources [flags]
```

## kascli config

Manage contexts (get-contexts, current-context, use-context, set-context, delete-context, view).

```
kascli config <subcommand> [flags]
```

### kascli config current-context

Show the current context.

```
kascli config current-context [flags]
```

### kascli config delete-context

Remove a context.

```
kascli config delete-context NAME [flags]
```

### kascli config get-contexts

List contexts.

```
kascli config get-contexts [flags]
```

### kascli config set-context

Create or update a context.

```
kascli config set-context NAME [flags]
```

| Flag | Meaning |
|---|---|
| `--auth-type string` | sha1 (default) or plain |
| `--current` | also switch current-context to this context |
| `--login string` | KAS login, e.g. w0123456 |
| `--password string` | store the password in the config file (visible in shell history; prefer `--password-stdin` or KAS_PASSWORD) |
| `--password-stdin` | read the password to store from stdin |
| `--two-factor` | the account uses two-factor authentication; ask for the one-time PIN on login |

### kascli config use-context

Set the current context.

```
kascli config use-context NAME [flags]
```

### kascli config view

Show the merged config (passwords redacted).

```
kascli config view [flags]
```

| Flag | Meaning |
|---|---|
| `--raw` | include passwords instead of REDACTED |

## kascli completion

Generate the autocompletion script for kascli for the specified shell.

```
kascli completion bash|fish|powershell|zsh [flags]
```

| Flag | Meaning |
|---|---|
| `--no-descriptions` | disable completion descriptions |

## kascli version

Print the kascli version.

```
kascli version [flags]
```

<!-- kascli:end -->
