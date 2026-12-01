# Changelog

## v1.0.0 — 2026-12-01

The first stable release. From here on, semantic versioning covers the
exported API of `kasapi` and `kasapitest`: `errors.Is`/`errors.As` against the
sentinels and `*APIError`, the types, fields and method signatures. Error
text beyond the `kasapi: ` prefix, `internal/` and the `kascli` command line
are outside the promise. `make apicompat`, part of `make check`, runs
gorelease against the latest tag and fails on an incompatible change.

Breaking:

- `FTP.Update`, `Databases.Update`, `DDNS.Update` and `Cronjobs.Update` take
  the identifier and a change struct — `FTPUserUpdate`, `DatabaseUpdate`,
  `DDNSUserUpdate`, `CronjobUpdate` — whose fields are pointers. Only the set
  fields are sent. Before, they sent every field of the object, so a field
  the caller left at its zero value reset the setting at KAS, and every field
  added later would have done the same to existing callers. `Create` is
  unchanged.

  ```go
  // v0.7
  err = c.FTP.Update(ctx, kasapi.FTPUser{Login: login, Path: "/web/", Comment: "deploy",
      Read: true, Write: false, List: true, VirusScan: true})
  // v1.0: name what changes; the rest keeps its value
  err = c.FTP.Update(ctx, login, kasapi.FTPUserUpdate{Write: new(false)})

  // v0.7
  err = c.Cronjobs.Update(ctx, job, "")
  // v1.0: name what changes; the HTTP user and password stay as they are
  err = c.Cronjobs.Update(ctx, job.ID, kasapi.CronjobUpdate{Active: new(false)}, "")

  // v1.0, rotating the HTTP password: user and password go together
  err = c.Cronjobs.Update(ctx, job.ID, kasapi.CronjobUpdate{
      HTTPUser: &job.HTTPUser,
  }, newPassword)
  ```

  An empty change struct is an error instead of a request. A set empty
  comment or URL is rejected before anything is sent. `CronjobUpdate.HTTPUser`
  and the password argument must be given together — to rotate the password,
  set `HTTPUser` to the stored user.
- `AccountHost.Kind` is an `AccountHostKind` with the constants
  `AccountHostNone`, `AccountHostDomain` and `AccountHostSubdomain`. Untyped
  string constants still compile; a `string` variable needs a conversion.
- `Database.UsedSpace` is an `int64`, like the other sizes.
- `MailingLists.Create` takes a `MailingListCreate{Label, Domain}` and the
  password: `Create(ctx, "announce", "example.com", pw)` becomes
  `Create(ctx, kasapi.MailingListCreate{Label: "announce", Domain: "example.com"}, pw)`.
  The request is unchanged. KAS refused every live attempt with the
  undocumented fault `no_active_listen_owner_found`; the struct lets a
  parameter that turns out to be needed arrive in 1.x as an optional field.
- `kasapitest.Server.WriteFault` is gone. A `Handler` reports a fault through
  its fault code; nothing outside the package could call `WriteFault`
  usefully.
- `Subaccount.TwoFactor` and `AccountSettings.TwoFactor` are a
  `TwoFactorMode` instead of a `bool`: `TwoFactorOn` (`Y`), `TwoFactorOff`
  (`N`) or `TwoFactorInherited` — what KAS reports for a subaccount, which a
  `bool` read as off. Any other value KAS reports is kept as it is.
  `a.TwoFactor` becomes `a.TwoFactor == kasapi.TwoFactorOn`.

Added:

- `ServerComponent` carries the two further entries `get_server_information`
  returns: `ServerName` and `IPv4Address` for the service `information`,
  `TLSFingerprintSHA1` and `TLSFingerprintSHA256` of the FTP certificate for
  the service `ftp`.

Changed:

- `kascli update ftpuser|database|ddnsuser|cronjob` sends only the given
  flags and no longer reads the object first. The one exception is `update
  cronjob --http-password-stdin` without `--http-user`, which reads the job to
  keep its stored user;
  `--http-user` without a password is an error, since KAS takes them as a
  pair.
- `kasapitest` escapes the fault code a `Handler` returns.
- `kascli get accounts|accountsettings` shows two-factor as `on`, `off` or
  `inherited`; `kascli get serverinfo` lists the server name and address and
  the FTP certificate fingerprint.

Documentation:

- The package documentation states the error policy; `Exec` documents how
  parameters are encoded and the shapes of its result; `Config.AuthType`
  documents the SHA1 default and that `kas_auth_type_disabled` calls for
  `AuthPlain`.
- `kasapitest.MapItem` documents that key and value are inserted verbatim;
  `Envelope` documents its use for raw-response tests.
- A `KasFloodDelay` of `0` is treated like a missing one: the client waits
  its 2 s default. `kasapitest.Server.FloodDelay` notes that `"0"` therefore
  slows tests down instead of speeding them up.
- The README names the services production use verifies and the ones whose
  notes stay; `scripts/verify-unconsumed.sh` records the read-only responses
  that verify the rest. A run against a live account confirmed the response
  fields of `get_accounts` (including the `max_mail_list` and `max_databases`
  aliases), `get_accountsettings`, `get_accountresources`,
  `get_server_information`, `get_space` (kB), `get_space_usage` (bytes) and
  `get_directoryprotection`; their notes are gone. A second run with
  throwaway objects confirmed `get_databases` and `get_sambausers`, that
  `add_sambauser` takes `samba_password` (the docs name
  `samba_new_password`), and the layout of `get_traffic`: the month total
  first as Day 0, then the days, FTP counters without traffic empty, an
  empty month an empty response. The separator of several SSH keys, mailing
  lists and the unit of `used_database_space` remain unverified; creating a
  mailing list failed with the undocumented fault
  `no_active_listen_owner_found`, also with active mailboxes on the list's
  domain, so MailingLists is the one service never exercised live.

## v0.7.0 — 2026-11-29

Additive; v0.6.0 code compiles unchanged. Two fixes change which error a
call returns — see Changed.

Added:

- `ErrZoneNotFound`, `ErrFloodProtection` and `ErrSession`. `*APIError` has
  an `Is` method, so `errors.Is` classifies a raw fault from `Exec` against
  these and `ErrNotFound` the same way a service error does.
- `DNS.Find` returns the records of a zone that match on name, type and
  data. `DNS.Ensure` returns the id of an identical record (name, type, data,
  aux) or creates it — the idempotent way to write an ACME TXT record.
- `Config` and `Client` implement `String`, `GoString` and `LogValue` with
  the password masked; a `Client` never prints its session token.

Changed:

- `zone_not_found` is `ErrZoneNotFound`, no longer `ErrNotFound`. A wrong
  zone or account says nothing about the records in it; as `ErrNotFound` it
  made a consumer that drops state on a missing object forget every record
  of the zone.
- `errors.Is(err, ErrNotFound)` is now true for an `*APIError` with a
  not-found code wherever it surfaces, including `Exec`, `List` and
  `Create`, not only where a service mapped it.
- When `add_dns_settings` reports no id and several identical records match,
  `DNS.Create` returns an error instead of the first match's id.
- After a fault and after the `KasAuth` handshake the client waits 2 s
  before the next request — neither reports a `KasFloodDelay`, and KAS
  counts them against flood protection all the same. Retry counts are
  unchanged. Endpoints on the loopback interface, such as `kasapitest`,
  are exempt.
- The handshake error reads `kasapi: authentication failed: <code>`, with the
  package prefix in front, as the package documentation states.

Fixed:

- XML nested deeper than 256 elements is rejected instead of being decoded
  recursively.
- `kasapitest` escapes the echoed action name, so an action with `<` or `&`
  yields well-formed XML.

## v0.6.0 — 2026-11-02

Hardening and API clean-up ahead of v1.0.0. The breaking changes are the
last ones planned before v1; terraform-provider-allinkl and
cert-manager-webhook-all-inkl need the matching edits when they move to this
release.

Breaking:

- `Subdomains.Create` takes a `HostSettings` instead of a path;
  `CreateWithSettings` is gone.
- `Cronjobs.Create` and `Cronjobs.Update` take the HTTP basic auth password
  as an argument; `Cronjob.HTTPPassword` is gone, so no object struct carries
  a secret.
- `MailAccount.ResponderActive` is gone; `Responder.Active` says the same.
- `AccountLimits` is a function that returns a copy, not a mutable slice.
- `New` refuses endpoints that are not https, except on the loopback
  interface, and reports a malformed endpoint at once instead of on the
  first call.
- `ErrNotFound` comes from an explicit list of the KAS fault codes that name
  the addressed object (`record_id_not_found`, `ftp_login_not_found`, ...).
  A fault about a missing prerequisite, such as `kas_login_not_found` or
  `email_domain_doesnt_exist`, is returned as the `*APIError` it is. Before,
  any code containing `not_found` or `doesnt_exist` passed as a missing
  object, which could make a consumer drop state it should have kept.
- `kasapitest` answers in the layout of a real KAS response: the request is
  echoed, parameters included, and `KasFloodDelay` sits inside `Response`.
  `Server.FloodDelay` sets it.

Fixed:

- The flood delay is read where KAS reports it, inside `Response`. The client
  read the top level, which never carries it, so every call waited the 2 s
  default; now it waits what the server asks for.
- A malformed response is reported by its shape, never its content. KAS
  echoes the request parameters, passwords included, in every response, and
  the error message used to print them.
- The default HTTP client does not follow redirects, which would have posted
  the credentials to the redirect target. It starts from Go's default
  transport, so the proxy settings and dial timeouts of the environment apply.
- `DNS.Create` and `Mail.CreateAccount` fall back to the lookup when KAS
  answers with a structure instead of an id; they used to return the
  structure's text as the id.
- A handshake KAS rejects is not retried with the same credentials.
- A session is extended on use, as KAS does with `session_update_lifetime`,
  and a lifetime of a minute or less no longer logs in on every call.
- `Accounts.UpdateOwnPassword` updates the stored password, so the client
  logs in again without a new `Client`.
- A call waiting for its turn on the client stops when its context ends.
- Responses are parsed in strict XML mode: every recorded KAS response parses
  strictly, so a malformed body is an error rather than a guessed tree. A
  fuzz test drives the decoder.
- `DNS.Update`, `Mail.UpdateForward` and the mailbox updates report a missing
  object as `ErrNotFound` like every other update.

kascli:

- `exec` redacts the passwords and the TLS private key KAS returns in `get_*`
  responses; `--raw` prints them.
- `get` on a resource without a getter is an error instead of silence.
- The config file is written atomically and gets mode 0600 back on every
  save; a world-readable file that stores a password is warned about. Without
  a home directory and `KASCONFIG`, kascli fails instead of writing
  credentials into the working directory.

Docs: the CI badge, the Go support policy, the error convention, examples on
pkg.go.dev, and that SHA1 authentication is not a security property.

## v0.4.0 — 2026-11-02

Typed services for the remaining KAS objects the API can read back. Request
parameters follow the KAS docs; response fields follow recorded KAS responses
and are not yet verified from this repository.

- `MailingLists` — `get_mailinglists`, `add/update/delete_mailinglist`.
  `Get` reports subscribers, post restriction and the Majordomo
  configuration; `Update` takes pointer fields so an unset list stays as it is.
- `DirectoryProtection` — `get/add/update/delete_directoryprotection`,
  identified by path and user. `Update` sends the password with the realm,
  as the docs require it.
- `Samba` — network drive users, `get_sambausers`,
  `add/update/delete_sambauser`. `add_sambauser` sends `samba_password`, as
  the recorded KAS response shows, not the documented `samba_new_password`.
- `Accounts` — subaccounts (`get_accounts`, `add/update/delete_account`),
  the logged-in account's settings (`get/update_accountsettings`), its
  resources (`get_accountresources`), SSH access and keys
  (`update_superusersettings`) and the server information
  (`get_server_information`).
- `Statistics` — `get_space`, `get_space_usage`, `get_traffic`.
- `Client.Logout` ends the session with `delete_session`.
- kascli: resources `mailinglists`, `directoryprotections`, `sambausers`,
  `accounts`, `accountsettings`, `accountresources`, `serverinfo`, `space`,
  `spaceusage` and `traffic`. `get` takes `--subaccounts`, `--year` and
  `--month`. `delete` on a resource without a delete verb now fails instead of
  doing nothing.
- Tooling: the release workflow builds with goreleaser 2.19.0; CI uses
  golangci-lint 2.15.0 and fleetlint 0.9.0.

## v0.3.4 — 2026-10-21

Build only. `go.mod` sets `toolchain go1.27.3`, so CI and the release build
kascli with Go 1.27.3 and its crypto/x509 fix (GO-2026-6809, CVE-2026-111943:
compromised intermediate certificates are distrusted). `golang.org/x/term`
moves to v0.47.0 and `golang.org/x/sys` to v0.49.0. The `go` directive stays
at 1.26.0. No code changes.

## v0.3.3 — 2026-10-14

Release integrity. No changes to the library API or to kascli behavior.

- `checksums.txt` is signed keyless with cosign; `checksums.txt.sigstore.json`
  holds the bundle. Each archive has an SPDX SBOM, and GitHub stores a SLSA
  build provenance attestation for every archive. The release notes show the
  `cosign verify-blob` command.
- Builds are reproducible: `-trimpath` and the commit timestamp as file time.
- A release runs only for a tag on main that passes `make check`.
- kascli's command code is split into smaller functions to meet the stricter
  linters (errorlint, gocognit, funlen). Behavior is pinned by the existing
  tests; coverage stays at 98.9%.

## v0.3.2 — 2026-10-14

Build only. `go.mod` sets `toolchain go1.26.9`, so CI and the release build
kascli with Go 1.26.9 and its standard library security fixes (net/http,
crypto/tls, html/template, net/textproto). The v0.3.1 binaries were built with
Go 1.26.0. The `go` directive stays at 1.26.0: the minimum Go for modules that
import kasapi does not change. No code changes.

## v0.3.1 — 2026-09-29

Documentation only. The README gains a reference of every object: its
service and methods, the `kascli` resource and its fields. No code changes.

## v0.3.0 — 2026-09-29

New services and settings in the library, write verbs for `kascli`, and tests
for every function. "Changed" lists what behaves differently for existing
callers.

Library:

- **Host settings.** `HostSettings` carries document root, redirect status,
  PHP version and the active flag for domains and subdomains.
  `Subdomains.CreateWithSettings`, `Subdomains.Update` and `Domains.Update`
  send the set fields only. `Subdomain` and `Domain` report the same settings
  plus `PHPDeprecated`, `InProgress` and the TLS state. `Subdomains.Create`
  sends no PHP version, so the host gets the KAS default, which the API
  documents as 7.1 — `CreateWithSettings` chooses one.
- **TLS.** `TLS.Update` installs a certificate and sets the HTTPS redirect
  and HSTS (`update_ssl`); `TLS.Get` reads the state of a host. Certificate
  and key are validated before the request: they must form a pair and name
  the host. The API has no parameter that requests a Let's Encrypt
  certificate — that switch exists in the KAS panel only.
  `HostTLS.LetsEncrypt` reports whether a host uses one.
- **Two-factor authentication.** `Config.OTP` supplies the one-time PIN,
  sent as `session_2fa` on every session handshake.
- **Mail.** `UpdateResponder` sets the autoresponder, with an optional time
  window. `UpdateState`, `UpdateAllowNets` and `UpdateWebmailAutologin`
  control activation, allowed clients and the panel's webmail login.
  `AvailableFilters`, `SetFilters` and `DeleteFilters` manage the standard
  filters. `MailAccount` reports all of it; `CreateAccount` sends an active
  responder and the allowed clients.
- **New services.** `FTP`, `Databases`, `Cronjobs` and `DDNS`, each with
  `List`, `Get`, `Create`, `Update` and `Delete`; `UpdatePassword` where the
  object has a password.
- `DNSRecord.Deletable`, `MailForward.SpamFilters` and
  `MailForward.InProgress`.
- `kasapitest.Server.OTP` makes the fake server require a one-time PIN;
  `Server.SessionLifetime` records the requested session lifetime.

CLI:

- Verbs `create` and `update` for every resource that has them; `update`
  changes only the flags that are given. `kascli api-resources` lists the
  verbs per resource.
- Resources `ftpusers`, `databases`, `cronjobs`, `ddnsusers`, `mailfilters`
  and `tls`. `get domains` and `get subdomains` show redirect, PHP version
  and TLS state in `-o wide`; `get mailaccounts -o wide` shows state, allowed
  clients and filters.
- Passwords are read from the terminal or, with `--password-stdin`, from
  stdin. No command takes one as a flag value.
- `--otp`, `KAS_OTP` and `config set-context --two-factor` for accounts with
  two-factor authentication.

Changed:

- Update methods treat the fault `nothing_to_do` as success. KAS sends it
  when an update matches the current state; returning it as an error made
  every idempotent caller handle it. This covers the existing `DNS.Update`,
  `Mail.Update*`, `Mail.UpdateForward` and `Subdomains.UpdatePath`.
- `Get` methods filter on the server (`record_id`, `domain_name`,
  `subdomain_name`, `mail_login`, `mail_forward`) instead of reading the full
  list. They still match the entry they asked for, so a response that
  ignores the filter cannot return the wrong object.
- List methods treat the fault `empty_list` as an empty result.
- `Subdomains.UpdatePath` and `Subdomains.Delete` recognize the API's
  `subdomain_doenst_exist` as `ErrNotFound`.
- `SessionLifetime` is capped at 30000 seconds, the documented maximum,
  instead of 3600. The default stays 1800.
- `kascli delete domain` answers "cannot be deleted" instead of "read-only":
  domains now have `update`.

Dependencies:

- `github.com/spf13/pflag` 1.0.10, now a direct dependency of `cmd/kascli`.
- Renovate proposes upgrades of the `go` directive, gated by approval in the
  Dependency Dashboard. Its default is not to propose them.

## v0.2.0 — 2026-07-16

Mail sender aliases, and two parameter fixes verified against the KAS API
documentation. KAS has no standalone mail-alias objects: sender aliases are a
mailbox property (`mail_sender_alias`), receiving aliases are forwards.

- `MailAccount.SenderAliases` and `MailService.UpdateSenderAliases`: the
  addresses a mailbox may use in the FROM header when sending. Read from
  `get_mailaccounts`, set on create and update. `kascli get mailaccounts`
  shows them in `-o wide` and as `senderAliases` in json/yaml.
- Fixed: copy addresses are sent as the single comma-separated `copy_adress`
  parameter, not `copy_adress_0..N`.
- Fixed: forward targets are sent as `target_0..target_9` (0-indexed), not
  `target_1..N`, which silently dropped one of ten targets. Forwards now
  reject more than 10 targets, and account actions validate copy addresses
  and sender aliases before calling the API.

## v0.1.0 — 2026-06-16

First release.

Library (package `kasapi`, standard library only):

- `KasAuth` sessions (SHA1 or plain), transparent re-authentication,
  flood-protection-aware with bounded retries, TLS 1.2 floor.
- `Client.Exec` for any KAS action; typed services for DNS, mail accounts, mail
  forwards, subdomains, and domains (read-only).
- `kasapitest`: an in-process fake KAS server for downstream tests.

CLI (`cmd/kascli`, kubectl-style, built on cobra):

- Contexts in a kubeconfig-like file (`~/.config/kasapi/config`, `$KASCONFIG`):
  `config get-contexts | current-context | use-context | set-context |
  delete-context | view`. `view` redacts passwords; `--raw` shows them.
- Verbs `get`, `delete`, `exec`, `api-resources`, `version`. Resource short
  names and output formats `table | wide | json | yaml | name`, `--no-headers`.
- `--help` for every command and `completion` for bash/zsh/fish/powershell.
- The password prompt disables terminal echo via `golang.org/x/term`; config and
  `-o yaml` use `gopkg.in/yaml.v3`.

Known limitations:

- Mail and subdomain field names follow the KAS panel documentation; verify them
  once against a real account. Verification notes are in the source.
