---
title: all-inkl tools
statement: One DNS record at all-inkl.com, four ways to write it
lead: >-
  Four open source tools for the KAS API of the hosting provider all-inkl.com. They change DNS records, certificates and
  hosting settings from a command or a file instead of the panel. Choose a record and a tool to see which one is for
  what.

# "Which one do I need?": the tool is an id of family.yaml.
needs:
  - want: Look something up or change it once, in a shell or a script
    use: kascli, the command line of kasapi
    tool: kasapi
    not: It keeps no state. It does not know what you created last week, and it cannot show a plan.
  - want: Call the KAS API from a Go program
    use: kasapi, the Go package
    tool: kasapi
    not: It is a client, not a service. Every other language needs its own SOAP client or `kascli -o json`.
  - want: Keep DNS records, mailboxes, subdomains, databases and cronjobs under version control
    use: terraform-provider-allinkl
    tool: terraform
    not: It does not register, move or delete a domain, and it cannot request a certificate from Let's Encrypt.
  - want: Certificates from Let's Encrypt in Kubernetes, wildcards included
    use: cert-manager-webhook-all-inkl
    tool: cert-manager
    not: It writes challenge records and nothing else, and it runs only inside a cluster with cert-manager.
  - want: DNS records that follow the Services, Ingresses and routes of a Kubernetes cluster
    use: external-dns-webhook-all-inkl
    tool: external-dns
    not: It sets no TTL, because KAS has none per record. Version 0.1.0 is tested against a fake of the API, not yet against a live account.
---

## When none of them fits

Order, move or cancel a domain in the KAS, the panel of all-inkl.com. The free Let's Encrypt certificate of a website
that all-inkl.com hosts is ordered there as well: the API has no call for it. For a home connection with a changing
address you need a dynamic DNS user. kascli and Terraform can create one, and your router sends the updates.

## What holds for all four

Each tool needs a KAS login such as `w0123456` and its password, and sees the zones of that login. The two webhooks
cannot use an account with two-factor authentication, because nobody is there to type the PIN.

KAS has two types of login, `sha1` and `plain`, and an account can refuse the first one with `kas_auth_type_disabled`.
kascli, the Go package and Terraform use `sha1` unless you set the type to `plain`. The webhook for cert-manager always
uses `plain`; the one for external-dns does so by default. Both types go through TLS.

After every call the KAS API names a delay that has to pass before the next one. The tools wait for it, or
for two seconds where the API names none, so a change of twenty records takes a while. Two tools that use one account at
the same time do not know of each other. The call that comes too early is answered with `flood_protection` and repeated
up to three times.

The snippets on this page are the syntax of kasapi 1.0.0, terraform-provider-allinkl 1.0.1,
cert-manager-webhook-all-inkl 1.1.0 and external-dns-webhook-all-inkl 0.1.0. All four are built on kasapi.
