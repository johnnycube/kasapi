---
title: kascli output formats and use in scripts
linkTitle: Output and scripts
weight: 70
description: Read kascli output as a table, JSON, YAML or names, what the exit status means, and how timeouts and pauses affect a script that changes many records.
---

kascli prints a table. `-o` selects another format for the same data:

| Format | What you get |
|---|---|
| `-o table` | the important columns; the default |
| `-o wide` | more columns where a type has them |
| `-o json`, `-o yaml` | a list of objects with every field |
| `-o name` | one `type/id` per line |

```console
$ kascli get domains -o wide
NAME          PATH            REDIRECT   PHP   ACTIVE   TLS           FORCE-HTTPS
example.org   /example.org/   0          8.4   true     letsencrypt   true
example.net   /example.net/   0          8.4   true     off           false
```

`--no-headers` drops the first line of a table. For anything a program reads, take JSON. The names of its fields are the
same in every run, the columns of a table are made for people.

```sh
kascli get subdomains -o json | jq -r '.[].fqdn'
```

Passwords and private keys are never part of the output, only [`exec --raw`](/docs/raw-actions) and
`config view --raw` show them.

## Exit status

A command that worked ends with 0. Every error ends with 1 and prints one line to standard error that starts with
`error:`. An update that changes nothing is no error, and a list without entries is none either.

## Time

Every kascli command logs in, waits two seconds and then makes its call. A loop over twenty records takes more than
forty seconds, and each command in it starts without knowing what delay the last answer named. A call that comes too
early is repeated up to three times; [flood protection](/docs/flood-protection) has the details.

`--timeout` limits one command, waiting included. The default is 90 seconds. Do not run several kascli commands for one
account in parallel, they get in each other's way.

For many changes at once, write a small [Go program](/docs/go-client). It logs in one time and keeps the pace that the
API asks for.

## Not covered by semantic versioning

Commands, flags and output of kascli can change in any release of kasapi. Pin the version in a script that has to keep
working. The Go package has the stable interface.
