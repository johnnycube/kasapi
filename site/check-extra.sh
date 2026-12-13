#!/usr/bin/env bash
# What shared/check.sh runs for this site alone: the kascli reference matches the command. It needs Go. Without Go it is
# skipped, except in CI, where site.yml installs it.
set -euo pipefail
if ! command -v go >/dev/null && [[ -z "${CI:-}" ]]; then
  echo "check-extra.sh: no Go here, the kascli reference is not checked" >&2
  exit 0
fi
"$(dirname "$0")/kascli-reference.py" --check
echo "The kascli reference matches kascli --help."
