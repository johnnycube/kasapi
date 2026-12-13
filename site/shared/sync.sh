#!/usr/bin/env bash
# Copies this repository's site/shared/ to the same place in other checkouts, or compares them.
#
# Usage: site/shared/sync.sh <checkout>...            copy from here to there
#        site/shared/sync.sh --check <checkout>...    list what differs; fails when something does
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
check=0
if [[ "${1:-}" == "--check" ]]; then check=1; shift; fi
[[ $# -gt 0 ]] || { sed -n '2,5p' "$0"; exit 2; }
status=0
for checkout in "$@"; do
  for target in "$checkout"/{site,hub}; do
    # site/ in every repository; kasapi also has hub/, which takes part only once it has a shared/ of its own
    [[ -d "$target/shared" || ( "$target" == */site && -d "$target" ) ]] || continue
    [[ "$(realpath -m "$target/shared")" == "$here" ]] && continue
    if [[ $check -eq 1 ]]; then
      diff -rq "$here" "$target/shared" || status=1
    else
      rsync -a --delete "$here/" "$target/shared/"
      echo "synced $target/shared"
    fi
  done
done
exit $status
