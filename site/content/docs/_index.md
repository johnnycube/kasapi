---
title: kasapi and kascli documentation
linkTitle: Docs
description: How to install kascli, log in to the KAS API of all-inkl.com, change DNS records and hosting objects, and use the kasapi package from Go.
weight: 1
sidebar:
  open: true
---

This is the documentation of kasapi {{< version >}}, a Go client for the KAS API of all-inkl.com, and of kascli, the
command line that comes with it. Start with [installing kascli](/docs/install) and [logging in](/docs/authentication).

| You want to | Read |
|---|---|
| list, add or change DNS records | [DNS records](/docs/dns-records) |
| manage mailboxes, subdomains, databases, FTP users or cronjobs | [Hosting objects](/docs/hosting-objects) |
| install a certificate, or get one for a wildcard | [TLS and Let's Encrypt](/docs/tls) |
| run an action that has no command | [Raw KAS actions](/docs/raw-actions) |
| use kascli in a script | [Output and scripts](/docs/output) |
| look up a flag | [kascli reference](/docs/kascli-reference) |
| call the API from Go | [Go client](/docs/go-client), [services and types](/docs/go-services), [errors](/docs/errors) |
| test Go code without an account | [Testing with kasapitest](/docs/testing) |
| know why a command takes seconds | [Flood protection](/docs/flood-protection) |
| understand an error message | [Troubleshooting](/docs/troubleshooting) |

KAS stands for Kunden-Administrations-System, the customer panel of all-inkl.com. The KAS API is its SOAP interface;
all-inkl.com documents the actions [in German](https://kasapi.kasserver.com/dokumentation/phpdoc/). kasapi and kascli
are unofficial.
