#!/usr/bin/env bash
# Copies this repository's site/family/ to the same place in other checkouts, or compares them.
#
# Usage: site/family/sync.sh <checkout>...            copy from here to there
#        site/family/sync.sh --check <checkout>...    list what differs; fails when something does
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
check=0
if [[ "${1:-}" == "--check" ]]; then check=1; shift; fi
[[ $# -gt 0 ]] || { sed -n '2,5p' "$0"; exit 2; }
status=0
for checkout in "$@"; do
  target="$checkout/site/family"
  [[ -d "$checkout/site" ]] || { echo "$checkout has no site/" >&2; status=1; continue; }
  [[ "$(realpath -m "$target")" == "$here" ]] && continue
  if [[ $check -eq 1 ]]; then
    diff -rq "$here" "$target" || status=1
  else
    rsync -a --delete "$here/" "$target/"
    echo "synced $target"
  fi
done
exit $status
