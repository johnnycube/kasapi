#!/usr/bin/env bash
# Copyright 2026 The kasapi Authors
# SPDX-License-Identifier: Apache-2.0
#
# Records the raw KAS responses of the read actions behind the services no
# consumer runs in production yet (Accounts, Statistics, MailingLists, Samba,
# DirectoryProtection) plus get_databases for the unit of used_database_space.
# The JSON files are compared with the structs afterwards; the verification
# notes in the source stay until that comparison is done.
#
# Read-only: every call is a get_* action through `kascli exec`, which
# redacts the passwords and keys KAS returns. Nothing is created or changed.
#
# Usage: scripts/verify-unconsumed.sh [context] [outdir]
#   context  kascli context to use (default: the current context)
#   outdir   where the JSON files go (default: verify-<date>)
# KAS_PASSWORD is used when set; otherwise the password is asked for once.
# An account with two-factor authentication needs a fresh PIN per call
# (KAS_OTP or the prompt), because every kascli run logs in on its own.
set -euo pipefail
umask 077 # the responses hold account data

context=${1:-}
outdir=${2:-verify-$(date +%Y%m%d-%H%M%S)}
kascli=${KASCLI:-kascli}

ctxflag=()
if [[ -n $context ]]; then
	ctxflag=(--context "$context")
fi

if [[ -z ${KAS_PASSWORD:-} ]]; then
	read -rsp "KAS password: " KAS_PASSWORD
	echo
	export KAS_PASSWORD
fi

mkdir -p "$outdir"

# action [key=value ...]; the file name carries the parameters.
run() {
	local name=$1
	for kv in "${@:2}"; do
		name+="_${kv//[^A-Za-z0-9]/-}"
	done
	echo "$1 ${*:2}"
	if "$kascli" "${ctxflag[@]}" exec "$@" -o json >"$outdir/$name.json" 2>"$outdir/$name.err"; then
		rm -f "$outdir/$name.err"
	else
		echo "  failed: $(cat "$outdir/$name.err")"
	fi
	# Each run is a new process with its own flood window; keep KAS calm.
	sleep 2
}

run get_accounts
run get_accountsettings
run get_accountresources
run get_server_information
run get_space
run get_space show_subaccounts=Y
run get_space_usage directory=/
# Statistics.Traffic sends no period for the current month; KAS has no
# traffic for it early on the first day, so the previous month is asked for
# explicitly as well. month is sent as a number, as Traffic sends it.
year=$(date +%Y)
month=$((10#$(date +%m)))
prev_year=$year
prev_month=$((month - 1))
if ((prev_month == 0)); then
	prev_year=$((year - 1))
	prev_month=12
fi
run get_traffic
run get_traffic "year=$year" "month=$month"
run get_traffic "year=$prev_year" "month=$prev_month"
run get_mailinglists
run get_sambausers
run get_directoryprotection
run get_databases

echo "responses in $outdir"
