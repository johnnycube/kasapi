---
title: Troubleshooting kascli and the KAS API
linkTitle: Troubleshooting
weight: 150
description: Error messages of kascli and fault codes of the all-inkl.com KAS API, such as kas_login_incorrect, flood_protection and zone_not_found, with causes.
---

kascli prints one line for an error. It starts with `error:`, names the operation and ends with the code that the KAS
API sent. The headings below are these messages. Look for the last part of yours.

## no credentials: set a context

```text
error: no credentials: set a context (kascli config set-context NAME --login ...) or KAS_LOGIN/KAS_PASSWORD
```

There is no login in the config file and none in `KAS_LOGIN`. [Set up a context](/docs/authentication#set-up-a-context).
Under `sudo` or in a cron job the home directory is another one, and with it the config file; set `KASCONFIG` there.

## authentication failed: kas_login_incorrect

The login or the password is wrong. The API wants the login of the KAS, `w` and digits, not a customer number, a mail
address or an FTP user. If `KAS_LOGIN` or `KAS_PASSWORD` is set, it wins over the context. `env | grep KAS_LOGIN` shows
a forgotten one.

## kas_auth_type_disabled

The account does not accept the SHA1 login. Change the context with `kascli config set-context main --auth-type plain`,
or in Go set `AuthType: kasapi.AuthPlain`.

## kasapi: zone_not_found

```text
error: listing DNS records for "example.com": kasapi: zone_not_found
```

KAS has no such zone for this login. Give the registered domain as the zone, `example.org` and not `www.example.org`.
`kascli get domains` lists the domains the login can see, and `kascli config current-context` the account in use.

## kasapi: flood_protection

```text
error: listing domains: kasapi: flood_protection
```

The call came too early four times in a row. Another program uses the same account, or a script runs several kascli
commands at once. Wait a moment, then run one command after the other. See
[two programs, one account](/docs/flood-protection#two-programs-one-account).

## context deadline exceeded

The command took longer than `--timeout`, 90 seconds by default. The pauses of the API count. Give it more time with
`--timeout 5m`.

## kasapi: not found

The ID does not exist, or no longer. `get` shows the current ones. IDs belong to a type: `f0123456` is an FTP user and
`m0123456` a mailbox.

## kasapi: in_progress

KAS is still applying the last change to this host. Repeat the command after a minute.

## no_active_listen_owner_found

KAS answered every `kascli create mailinglist` on the account it was tested with like this. The documentation of the API
does not mention the code, and its cause is not known; a setting of the account or of the panel is likely. Create the
list in the KAS panel.

## --zone is required for dnsrecords

```text
error: --zone is required for dnsrecords (e.g. kascli get dns --zone example.com)
error: --zone is required: the current record is read from it
```

Records belong to a zone. `get` and `update` need it, `delete` works with the ID alone.

## the server doesn't have a resource type

kascli does not know the word after the verb. The message lists the types it knows, and `kascli api-resources` shows
them with their short names.

## domains cannot be deleted with kascli

```text
error: domains cannot be deleted with kascli; use 'kascli exec delete_domain ...' if you really mean it
```

That is on purpose. Delete a domain in the KAS panel.

## redirect status must be 0, 301, 302 or 307

KAS knows no other redirects, so there is no 308. kascli checks this before it sends anything.

## API endpoint must use https

```text
error: kasapi: API endpoint "http://192.0.2.1/" must use https
```

`KAS_API_ENDPOINT` or `KAS_AUTH_ENDPOINT` is set to an `http` address. That is allowed on the loopback interface only,
for [tests](/docs/testing). Unset both to talk to all-inkl.com.

## warning: password stored in plaintext

Not an error. The password stands in the config file, as you asked.
[Store it elsewhere](/docs/authentication#keep-the-password-out-of-the-shell-history) if that is not what you want.

## Report something else

Search the [issues](https://github.com/johnnycube/kasapi/issues) or open one, with the command, the message and
`kascli version`. Leave out logins, and never paste the output of `--raw`.
