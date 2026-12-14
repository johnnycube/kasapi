#!/usr/bin/env bash
# Builds the site into public/ and checks it. The same file in every repository that has such a site.
#
# 1. versions.py check: hugo.yaml, versions/ and versions/versions.json agree. A file in assets/ that shared/assets/ also
#    has needs shared/assets mounted first. check-deploy.py: a site under a path is deployed into that path, so that it
#    does not remove the other sites of its host.
# 2. The accent in assets/css/tokens.css and the --primary-* values the theme wants are the same colour.
# 3. `hugo --minify` without network (unshare -rn, where the system allows it) and with --panicOnWarning: whatever the
#    theme would download, a page without description and a missing page fail the build. Then once more with next, the
#    pages of the coming release, into a temporary directory: public/ does not have them, so a mistake in content/ would
#    only show on the day of the release. The built site has its error page, and the .htaccess that makes Apache show it.
# 4. check-hosts.py: no page names a source on another host, in either build.
# 5. check-links.py: every link and anchor on the site resolves, in every version, in next and in the Markdown of the
#    pages; title, description, one h1, canonical.
# 6. a11y-check.mjs: contrast, focus, the menu on a phone, no sideways scrolling, and no request to another host while a
#    browser shows the pages. Needs Node 22 and Chromium; skipped with a message where one is missing, and a failure
#    with A11Y=require. Use that before a merge.
#
# Usage: [A11Y=require] [NEXT_DIR=directory] shared/check.sh      from site/ or anywhere
#        NEXT_DIR keeps the build with next there, for a caller that checks more in it. It is emptied first.
set -euo pipefail
cd "$(dirname "$0")/.."

base="$(sed -n 's/^baseURL: *"\{0,1\}\([^" ]*\).*/\1/p' hugo.yaml)"
path="$(sed -E 's#^https?://[^/]+##' <<<"$base")"

echo "== Versions"
python3 shared/versions.py check

# Of two mounts Hugo takes the last one for assets (and the first one for layouts). The wrong order is silent: the site
# would build with the shared file instead of its own.
own="$(comm -12 <(cd assets && find . -type f | sort) <(cd shared/assets && find . -type f | sort))"
if [[ -n "$own" ]] && ! awk '/source: shared\/assets,/ { s = NR } /source: assets,/ { a = NR } END { exit !(s && a > s) }' hugo.yaml; then
  echo "   FAIL: hugo.yaml must mount shared/assets before assets, or these files of the site are ignored: ${own//$'\n'/ }"
  exit 1
fi

if [[ "${path:-/}" != "/" ]]; then
  echo "== Deployed into $path"
  python3 shared/check-deploy.py "$base"
fi

echo "== Palette"
python3 - <<'PY'
import colorsys, re, sys
css = open("assets/css/tokens.css").read()
bad = []
for theme, selector in (("light", r":root"), ("dark", r"\.dark")):
    block = "".join(re.findall(selector + r"\s*\{([^}]*)\}", css))
    get = lambda name: (re.search(rf"--{name}:\s*([^;]+);", block) or [None, None])[1]
    accent, hue, saturation = get("poc-accent"), get("primary-hue"), get("primary-saturation")
    if not (accent and re.fullmatch(r"#[0-9a-fA-F]{6}", accent.strip()) and hue and saturation):
        bad.append(f"{theme}: --poc-accent (as #rrggbb), --primary-hue or --primary-saturation is missing")
        continue
    h, l, s = colorsys.rgb_to_hls(*(int(accent.strip()[i:i + 2], 16) / 255 for i in (1, 3, 5)))
    if abs(h * 360 - float(hue.replace("deg", ""))) > 1 or abs(s * 100 - float(saturation.replace("%", ""))) > 1:
        bad.append(f"{theme}: --poc-accent is hsl({h * 360:.0f} {s * 100:.0f}% {l * 100:.0f}%), --primary-* say {hue} {saturation}")
sys.exit("\n".join("   FAIL: " + b for b in bad) if bad else 0)
PY

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
next="${NEXT_DIR:-$work/next}"
run=(env HUGO_MODULE_PROXY=off GOFLAGS=-mod=vendor HUGO_CACHEDIR="$work/cache")
network="cut"
if unshare -rn true 2>/dev/null; then run=(unshare -rn "${run[@]}"); else network="NOT cut (unshare -rn is not available)"; fi
build() { # environment, directory, name
  rm -rf "$2"
  if ! "${run[@]}" HUGO_ENVIRONMENT="$1" hugo --minify --gc --panicOnWarning --destination "$2" >"$work/log" 2>&1 ||
    grep -Eq '^(WARN|ERROR)' "$work/log"; then
    cat "$work/log"
    echo "== FAIL: $3"
    exit 1
  fi
}
echo "== Build, network $network"
build production "$PWD/public" "the build"
# Files beside a page (pictures, data) are published on their own, also for a page that is not rendered.
if [[ -e public/next ]]; then
  echo "   FAIL: files of the coming release are in the built site, in public/next/"
  exit 1
fi
# Apache shows 404.html only when .htaccess names it, with the path on the host.
if ! grep -qsx "ErrorDocument 404 ${path:-/}404.html" public/.htaccess || [[ ! -s public/404.html ]]; then
  echo "   FAIL: public/.htaccess does not name ${path:-/}404.html, or the page is missing"
  exit 1
fi
echo "== Build with next, the coming release"
build development "$next" "the build with next, from content/"

fail=0
echo "== Nothing from another host"
python3 shared/check-hosts.py public "$base" || fail=1
python3 shared/check-hosts.py "$next" "$base" || fail=1

echo "== Links and what search results need"
python3 shared/check-links.py public "$base" || fail=1
python3 shared/check-links.py --next "$next" "$base" || fail=1

if [[ -x check-extra.sh ]]; then
  echo "== check-extra.sh"
  ./check-extra.sh || fail=1
fi

echo "== Accessibility"
a11y="checked"
if ! node -e 0 >/dev/null 2>&1; then
  a11y="NOT checked (no Node)"
  [[ "${A11Y:-}" == "require" ]] && fail=1
else
  status=0
  BASE_PATH="$path" BASE_URL="$base" node shared/a11y-check.mjs public || status=$?
  case $status in 0) ;; 77) a11y="NOT checked" ;; *) fail=1 ;; esac
fi

if [[ $fail -ne 0 ]]; then echo "== FAIL"; exit 1; fi
echo "== PASS, accessibility $a11y"
