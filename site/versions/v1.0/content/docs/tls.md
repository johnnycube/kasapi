---
title: TLS certificates and Let's Encrypt at all-inkl.com
linkTitle: TLS and Let's Encrypt
weight: 50
description: Install a certificate on an all-inkl.com host with kascli, and get a Let's Encrypt wildcard certificate through the DNS-01 challenge with certbot hooks.
---

kascli installs a certificate that you bring and sets the HTTPS redirect and HSTS of a host. It cannot order the free
Let's Encrypt certificate of the KAS: the API has no call for that. Switch it on in the panel, under Domain → Edit →
SSL protection → Let's Encrypt.

A wildcard certificate, or a certificate for a machine outside the hosting, needs the DNS-01 challenge, and that works
through the API.

## Show the certificate of a host

```console
$ kascli get tls blog.example.org
HOST               ACTIVE   TYPE    FORCE-HTTPS   HSTS-MAX-AGE
blog.example.org   true     LE90D   true          -1
```

`LE90D` is the Let's Encrypt certificate from the panel. An HSTS age of `-1` means that HSTS is off.

## Install a certificate

```console
$ kascli update tls blog.example.org --cert fullchain.pem \
> --key privkey.pem --force-https
tls/blog.example.org updated
```

kascli checks the files before anything leaves the machine. Certificate and key have to belong together, and the
certificate has to name the host:

```console
$ kascli update tls www.example.org --cert fullchain.pem --key privkey.pem
error: kasapi: certificate does not cover www.example.org: x509: certificate is valid for blog.example.org, not www.example.org
```

`--bundle` takes the intermediate certificates as a file of their own. `--hsts-max-age 31536000` turns on HSTS for a
year. `kascli update tls blog.example.org --active=false` stops serving the certificate; there is no command that
deletes one.

## A Let's Encrypt wildcard with certbot

For DNS-01, the CA gives you a value and looks for it in a TXT record named `_acme-challenge`. certbot runs a script
of yours to write the record and another one to remove it, at the first certificate and at every renewal.

The renewal runs from a timer, as root and without your environment. So the login, the password and the two scripts
stand in a directory that only root can read. Do all of this as root, after `sudo -i`.

**The login.** `KASCONFIG` gives certbot a config file of its own. In bash:

```bash
install -d -m 700 /etc/letsencrypt/kas
export KASCONFIG=/etc/letsencrypt/kas/config
read -rsp 'KAS password: ' password
printf '%s\n' "$password" | kascli config set-context certbot --login w0123456 --password-stdin
unset password
kascli get dnsrecords --zone example.org
```

The password is now in that file in plain text, because nobody is there to type it at a renewal. A
[subaccount](/docs/authentication#a-subaccount-for-scripts) that owns the domain keeps the rest of the hosting out of
reach.

**The script that writes the record**, `/etc/letsencrypt/kas/auth.sh`. It prints the ID of the new record, and after the
last name of the certificate it waits for the name servers:

```sh
#!/bin/sh
set -eu
export KASCONFIG=/etc/letsencrypt/kas/config
created=$(/usr/local/bin/kascli create dnsrecord --zone example.org \
  --name _acme-challenge --type TXT --data "$CERTBOT_VALIDATION")
created=${created#dnsrecord/}
echo "${created% created}"
if [ "$CERTBOT_REMAINING_CHALLENGES" -eq 0 ]; then
  sleep 120
fi
```

**The script that removes it**, `/etc/letsencrypt/kas/cleanup.sh`. certbot hands it what the first one printed:

```sh
#!/bin/sh
set -eu
export KASCONFIG=/etc/letsencrypt/kas/config
/usr/local/bin/kascli delete dnsrecord "$CERTBOT_AUTH_OUTPUT"
```

**The certificate.** certbot remembers the paths of the scripts for the renewal, so they have to be absolute:

```sh
chmod 700 /etc/letsencrypt/kas/auth.sh /etc/letsencrypt/kas/cleanup.sh
certbot certonly --manual --preferred-challenges dns \
  --manual-auth-hook /etc/letsencrypt/kas/auth.sh \
  --manual-cleanup-hook /etc/letsencrypt/kas/cleanup.sh \
  -d example.org -d '*.example.org'
```

`certbot renew --dry-run` then shows whether the renewal works, with a test certificate of Let's Encrypt. To bring the
renewed certificate to a host at all-inkl.com, run `kascli update tls` in a script given with `--deploy-hook`.

The whole recipe, renewal included, ran with certbot 5 against a fake of the KAS API and against Pebble, the test CA of
Let's Encrypt. Pebble was set to accept every name without a look at the DNS, so the 120 seconds are untested. How long
the name servers need is not documented; raise the number if the check fails.

In a Kubernetes cluster, [cert-manager-webhook-all-inkl](https://allinkl.johanneskueber.com/cert-manager/) does the same
for cert-manager.
