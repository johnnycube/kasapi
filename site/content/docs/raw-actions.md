---
title: Run any KAS API action with kascli exec
linkTitle: Raw KAS actions
weight: 60
description: kascli exec sends any action of the all-inkl.com KAS API with its raw parameters and prints the answer as JSON or YAML, with passwords redacted.
---

`kascli exec` runs an action of the KAS API by its own name, with its own parameters. It is for the actions that have no
command, and for a look at what the API returns.

```console
$ kascli exec get_databases
[
  {
    "database_allowed_hosts": "192.0.2.7",
    "database_comment": "shop",
    "database_login": "d0123456",
    "database_name": "d0123456",
    "database_password": "REDACTED",
    "used_database_space": "2048"
  }
]
```

KAS returns the passwords of its objects in plain text. kascli replaces them, and the private keys of certificates, with
`REDACTED`. `--raw` prints them.

## Parameters

Parameters are `key=value` pairs, named as in the
[KAS API documentation](https://kasapi.kasserver.com/dokumentation/phpdoc/) (German). Flags are `Y` and `N`.

```console
$ kascli exec add_dns_settings zone_host=example.org. record_type=TXT \
> record_name=_test record_data=hello record_aux=0
"1008"
```

A raw action gets no help: `zone_host` needs the dot at its end here, which the typed commands add by themselves.

The word `exec` can be left out where the action has an underscore in its name. `kascli get_databases` is the same
command.

## Secrets in parameters

`kascli exec` has no way to read a parameter from a file or from a prompt. A password or a private key that you pass as
`key=value` is written to the history of the shell, and while the command runs every user of the machine can read it in
the process list. A variable in its place, such as `"mail_password=$password"`, keeps it out of the history and not out
of the process list.

- Use the command for the object if there is one. [All that set a password](/docs/authentication#passwords-of-new-objects)
  ask for it or take it with `--password-stdin`, and `kascli update tls` reads the key from a file.
- For the other actions, call [`Exec` of the Go client](/docs/go-client#actions-without-a-method). Its parameters do not
  show up in the process list.

## Actions without a command

| Action | What it does |
|---|---|
| `get_softwareinstall`, `add_softwareinstall` | list the software installer's programs, install one |
| `add_symlink` | create a symbolic link; KAS has no action that lists or removes one |
| `update_chown` | set the owner of a path |
| `reset_dns_settings` | set a zone back to the records KAS gives it |
| `move_domain`, `move_subdomain` | move a host to another account |
| `get_topleveldomains` | list the top-level domains on offer |
| `add_domain`, `delete_domain` | add or delete a domain |

`add_domain` can order a domain, and an order costs money. That is why kascli has no command for it, and no safety net
around it either.
