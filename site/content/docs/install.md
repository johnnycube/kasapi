---
title: Install kascli and the kasapi Go module
linkTitle: Install
weight: 10
description: Install kascli from a release archive or with go install on Linux, macOS and Windows, verify the download, and add the kasapi module to a Go project.
---

kascli is one binary without dependencies. Every release of kasapi has archives for Linux, macOS and Windows on amd64
and arm64. You need a KAS login such as `w0123456` to use it.

## From a release archive

On Linux; for macOS replace `linux` with `darwin`, for an ARM machine `amd64` with `arm64`:

```sh
version=1.0.0
url=https://github.com/johnnycube/kasapi/releases/download/v$version
curl -fLO "$url/kasapi_${version}_linux_amd64.tar.gz"
curl -fLO "$url/checksums.txt"
sha256sum --check --ignore-missing checksums.txt
tar -xzf "kasapi_${version}_linux_amd64.tar.gz" kascli
sudo install kascli /usr/local/bin/
```

`sha256sum` answers with `kasapi_1.0.0_linux_amd64.tar.gz: OK`. macOS has `shasum -a 256` in its place. For Windows,
take the `.zip` from the [release page](https://github.com/johnnycube/kasapi/releases).

```console
$ kascli version
kascli version 1.0.0
```

## Verify the signature

The checksums are signed with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) by the release
workflow of the repository. With `checksums.txt` from above:

```sh
curl -fLO "$url/checksums.txt.sigstore.json"
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/johnnycube/kasapi/.github/workflows/release.yml@refs/tags/v$version" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
```

cosign prints `Verified OK`. An SBOM in SPDX format lies beside every archive, named like the archive with
`.spdx.json` at the end.

## With Go

```sh
go install github.com/johnnycube/kasapi/cmd/kascli@latest
```

The binary lands in `$(go env GOPATH)/bin`. Built this way, `kascli version` prints `kascli version dev`, because only
the release build writes the number into the binary.

## Shell completion

kascli writes completion scripts for bash, zsh, fish and PowerShell. For bash, in the current shell:

```sh
source <(kascli completion bash)
```

`kascli completion zsh --help` and its siblings say where to put the script so that every new shell has it.

## The Go module

```sh
go get github.com/johnnycube/kasapi
```

The module needs Go 1.26 or newer. The `kasapi` package imports the standard library only. cobra, yaml.v3 and
`x/term` stand in the same `go.mod` for kascli, and Go does not compile them into a program that uses the package
alone. Continue with the [Go client](/docs/go-client).
