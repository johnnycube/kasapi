---
title: Manage DNS records at all-inkl.com
linkTitle: DNS records
weight: 30
description: List, create, change and delete DNS records of an all-inkl.com zone with kascli, including MX, SPF and ACME TXT records, and what the KAS API refuses.
---

kascli reads and writes the records of every zone that the KAS login manages. A zone is a registered domain such as
`example.org`; a record under a subdomain has a dotted name in that zone, for example `www.blog`.

## List the records of a zone

```console
$ kascli get dns --zone example.org
ID     NAME     TYPE   DATA                 AUX
1001   <none>   NS     ns5.kasserver.com.   0
1002   <none>   NS     ns6.kasserver.com.   0
1003   <none>   A      192.0.2.10           0
1004   <none>   MX     mail.example.org.    10
```

`dns` is short for `dnsrecords`. `<none>` in the name column is the apex, `example.org` itself. `AUX` is the priority of
an MX record.

## Create a record

```console
$ kascli create dnsrecord --zone example.org --name www \
> --type CNAME --data example.org.
dnsrecord/1005 created
```

The number is the ID of the record, which you need to change or delete it. Leave out `--name` for the apex:

```console
$ kascli create dnsrecord --zone example.org \
> --type TXT --data "v=spf1 a mx -all"
dnsrecord/1006 created
$ kascli create dnsrecord --zone example.org \
> --type MX --aux 20 --data mx2.example.org.
dnsrecord/1007 created
```

Write host names in `--data` with the dot at the end. Without it a name server reads them as relative to the zone.

`create` always adds a record. Running the same command twice makes two records. The Go client has
[`DNS.Ensure`](/docs/go-client#create-a-record-once), which looks first.

## Change a record

```console
$ kascli update dnsrecord 1005 --zone example.org --data web.example.org.
dnsrecord/1005 updated
```

Only the flags you give are changed. `--zone` is needed, because kascli reads the current record from the zone to keep
the rest of it. An update that changes nothing succeeds as well.

The type of a record is fixed. To turn an A record into a CNAME, delete it and create the new one.

## Delete a record

```console
$ kascli delete dnsrecord 1005
dnsrecord/1005 deleted
$ kascli delete dnsrecord 1005
error: kasapi: not found
```

kascli does not ask before it deletes.

## Records that cannot be changed

KAS marks some records as its own, among them the NS records of a zone. `-o wide` shows the marks:

```console
$ kascli get dns --zone example.org -o wide
ID     NAME     TYPE    DATA                 AUX   ZONE          CHANGEABLE   DELETABLE
1001   <none>   NS      ns5.kasserver.com.   0     example.org   false        false
1002   <none>   NS      ns6.kasserver.com.   0     example.org   false        false
1003   <none>   A       192.0.2.10           0     example.org   true         true
1004   <none>   MX      mail.example.org.    10    example.org   true         true
```

## No TTL

The KAS API has no TTL per record, so kascli has no flag for one.

## All records of one type

kascli does not filter. The JSON output and [jq](https://jqlang.org/) do:

```sh
kascli get dns --zone example.org -o json |
  jq -r '.[] | select(.type == "TXT") | "\(.id) \(.name) \(.data)"'
```
