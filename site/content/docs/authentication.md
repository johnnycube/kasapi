---
title: Log in to the KAS API with kascli
linkTitle: Authentication
weight: 20
description: Contexts for several all-inkl accounts, the password from a prompt, a variable or a password manager instead of the shell history, and two-factor login.
---

kascli logs in to the KAS API with the login and the password of the KAS, the customer panel of all-inkl.com. The login
belongs into a context. The password can come from a prompt, from the environment or from the config file.

## Set up a context

A context is a name for one account. `--current` makes it the default:

```console
$ kascli config set-context main --login w0123456 --current
Context "main" modified in /home/alice/.config/kasapi/config.
$ kascli config set-context shop --login w0999999
Context "shop" modified in /home/alice/.config/kasapi/config.
$ kascli config get-contexts
CURRENT   NAME   LOGIN      AUTH-TYPE
*         main   w0123456   sha1
          shop   w0999999   sha1
```

`kascli config use-context shop` switches the default, and `--context shop` selects an account for one command. A
[subaccount](#a-subaccount-for-scripts) is a login of its own and sees only what belongs to it.

Nothing has been sent to the API so far. `kascli get domains` is a good first call.

## Keep the password out of the shell history

A shell writes arguments into its history, and other users of the machine see them in the process list. Three places of
kascli take a secret as an argument all the same:

- `kascli config set-context --password`. Use `--password-stdin`.
- `--otp`. A PIN works once and for a short time. `KAS_OTP` or the question of kascli keep it out of the arguments.
- `kascli exec`, where a password is a parameter like any other. [Raw KAS actions](/docs/raw-actions#secrets-in-parameters)
  says what to do instead.

For the password of your login there are three ways without an argument.

**Let kascli ask.** Without a password, every command asks for it and does not show what you type:

```console
$ kascli get domains
Password for w0123456:
```

**Set `KAS_PASSWORD` for the session.** Read it without an echo, then export it. In bash:

```bash
read -rsp 'KAS password: ' KAS_PASSWORD && export KAS_PASSWORD
```

In zsh the prompt stands at another place: `read -rs 'KAS_PASSWORD?KAS password: ' && export KAS_PASSWORD`.

Every program that you start from this shell afterwards gets the variable too. Remove it when you are done:

```sh
unset KAS_PASSWORD
```

**Take it from a password manager.** The shell history then holds the command and not the password, and the variable
exists for this one command only. With `pass`:

```sh
KAS_PASSWORD="$(pass show kas/w0123456 | head -n1)" kascli get domains
```

`pass show` prints the whole entry, and by convention the password is its first line. `head -n1` drops the others.

`KAS_LOGIN` and `KAS_PASSWORD` win over the context, so a CI job needs no config file at all.

## Store the password in the config file

```console
$ pass show kas/w0123456 | head -n1 | kascli config set-context main --password-stdin
Context "main" modified in /home/alice/.config/kasapi/config.
warning: password stored in plaintext (file mode 0600); KAS_PASSWORD or the interactive prompt avoid this
```

The file is not encrypted. kascli writes it with mode `0600` and warns when the file holds a password and others may
read it. `kascli config view` shows the file with the password replaced by `REDACTED`; `--raw` shows the password.

Windows has no such file modes. The file is `%USERPROFILE%\.config\kasapi\config`, for example
`C:\Users\alice\.config\kasapi\config`, and has the permissions of the directory it is in. kascli does not warn there
when others may read it.

## A subaccount for scripts

A script, a CI job or a cluster does not need the login of your main account. KAS has subaccounts below a main or
reseller account. Each has a login and a password of its own, and sees only the domains, mailboxes and databases that
belong to it. Whoever finds its password does not reach the rest.

`kascli create account` creates one. `--dns-settings` lets it edit DNS records, and `--limit` sets how many objects of
each kind it may have; [the reference](/docs/kascli-reference#kascli-create-account) lists them. There is no switch for
single actions of the API. The domain has to belong to the subaccount before it can change its records, and moving it
there is a [raw action](/docs/raw-actions#actions-without-a-command) or a step in the panel.

The commands that create and change accounts follow the documentation of KAS. They were not run against a live account.

## Two-factor authentication

Mark the context, and kascli asks for the one-time PIN on every login:

```sh
kascli config set-context main --two-factor
```

`KAS_OTP` or `--otp` supply the PIN without a question, which helps in a script that has the TOTP secret. Every kascli
command is a login of its own, so every command needs a PIN.

The PIN goes to the API as the parameter `session_2fa`, as its documentation describes. No account with two-factor
authentication was available to confirm it.

## Passwords of new objects

`create mailaccount`, `create database` and the other commands that set a password have no flag for it either. They ask
for it at the terminal, or read it from a pipe with `--password-stdin`.

```sh
pass show db/shop | head -n1 | kascli create database --comment shop --password-stdin
```

Set `KAS_PASSWORD` for this, or store the password in the context: the pipe is taken, so kascli cannot ask for the KAS
password as well. `create account` reads two lines: the KAS password of the new account, then its FTP password.

## The authentication type

kascli sends the SHA1 digest of the password, not the password. The digest is worth as much as the password to anyone
who reads it, so TLS is what protects the login either way. An account that refuses SHA1 answers with
`kas_auth_type_disabled`. Switch that context to the other type:

```sh
kascli config set-context main --auth-type plain
```

## Environment variables

`KAS_LOGIN`, `KAS_PASSWORD`, `KAS_OTP` and `KAS_AUTH_TYPE` each replace the value of the context, and `KASCONFIG` names
another config file. The [reference](/docs/kascli-reference#environment-variables) has the list. The Go package
does not read them; a program built on it [passes its settings itself](/docs/go-client#configuration).

## The config file

```yaml
apiVersion: v1
kind: Config
current-context: main
contexts:
    - name: main
      login: w0123456
      two-factor: true
    - name: shop
      login: w0999999
      auth-type: plain
```

`password` is the one other key of a context. `kascli config delete-context shop` removes an entry.
