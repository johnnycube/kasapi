#!/usr/bin/env bash
# Builds the hub into public/ and checks it with the parts of ../site/shared/check.sh that fit a site of one page.
#
# 1. `hugo --minify` without network (unshare -rn, where the system allows it) and with --panicOnWarning.
# 2. The page loads nothing from another host.
# 3. check-links.py: links, title, description, one h1, canonical. The four tools are other sites of the same host, so
#    stand-ins for their pages are put beside a copy of the hub. One of them is /kasapi/licences/, taken from ../site.
# 4. The tools of family.yaml against robots.txt, the JSON-LD and site.yml: the hub's deploy has to exclude the directory
#    of every other site, or rsync --delete removes it.
# 5. a11y-check.mjs, twice: the page as it is, and with all snippets shown, as a browser without :has() shows them.
#    The check wants a version picker, which the hub does not have; that one message is no failure here.
#
# Usage: [A11Y=require] hub/check.sh      from anywhere
set -euo pipefail
cd "$(dirname "$0")"
shared=../site/shared
base="https://allinkl.johanneskueber.com/"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0

run=(env HUGO_CACHEDIR="$work/cache" HUGO_ENVIRONMENT=production)
network="cut"
if unshare -rn true 2>/dev/null; then run=(unshare -rn "${run[@]}"); else network="NOT cut (unshare -rn is not available)"; fi
echo "== Build, network $network"
rm -rf public
if ! "${run[@]}" hugo --minify --gc --panicOnWarning >"$work/log" 2>&1 || grep -Eq '^(WARN|ERROR)' "$work/log"; then
  cat "$work/log"
  echo "== FAIL: the build"
  exit 1
fi

# Apache shows 404.html only when .htaccess names it.
if ! grep -qsx "ErrorDocument 404 /404.html" public/.htaccess || [[ ! -s public/404.html ]]; then
  echo "   FAIL: public/.htaccess does not name /404.html, or the page is missing"
  fail=1
fi

echo "== Nothing from another host"
mapfile -t files < <(find public -type f \( -name '*.html' -o -name '*.css' -o -name '*.svg' \) | sort)
if LC_ALL=C grep -oP "(?i)((?<![\\w-])(src|srcset|action)\\s*=\\s*[\"']?|url\\(\\s*[\"']?|@import\\s+[\"']?)(https?:)?//(?!allinkl\\.johanneskueber\\.com)[^\"' >)]+|<link\\b(?![^>]*\\brel=[\"']?canonical)[^>]*?\\bhref\\s*=\\s*[\"']?https?://(?!allinkl\\.johanneskueber\\.com)[^\"' >]+" "${files[@]}"; then
  echo "   FAIL: the hub loads the above from another host"
  fail=1
fi

echo "== Links and what search results need"
cp -r public "$work/site"
for path in $(sed -n 's/^    path: *//p' ../site/family/data/family.yaml) $([[ -f ../site/content/licences.md ]] && echo /kasapi/licences/); do
  mkdir -p "$work/site$path"
  echo '<meta name="robots" content="noindex">' >"$work/site${path}index.html"
  touch "$work/site${path}llms.txt"
done
python3 "$shared/check-links.py" "$work/site" "$base" || fail=1

echo "== The tools: robots.txt, JSON-LD and the workflow"
python3 - <<'PY' || fail=1
import json, re, sys
family = open("../site/family/data/family.yaml").read()
paths = re.findall(r"^    path: /(\S+/)$", family, re.M)
if not paths or len(paths) != len(re.findall(r"^  - id:", family, re.M)):
    sys.exit(f"   FAIL: family.yaml has a tool without a line `path: /…/`, found {paths}")

robots, page = open("public/robots.txt").read(), open("public/index.html").read()
sitemaps = re.findall(r"^Sitemap: https://allinkl\.johanneskueber\.com/(.*)sitemap\.xml$", robots, re.M)
if sitemaps != ["", *paths]:
    sys.exit(f"   FAIL: robots.txt names the sitemaps of {sitemaps}, wanted the hub and {paths}")
graph = json.loads(re.search(r'<script type="?application/ld\+json"?>(.*?)</script>', page, re.S)[1])["@graph"]
tools = next(node for node in graph if node["@type"] == "ItemList")["itemListElement"]
if len(tools) != len(paths):
    sys.exit(f"   FAIL: the JSON-LD lists {len(tools)} tools, family.yaml {len(paths)}")

# The hub is deployed with rsync --delete into the directory that holds the other sites.
jobs = re.split(r"^  (?=[\w-]+:$)", open("../.gitea/workflows/site.yml").read(), flags=re.M)
hub = next((job for job in jobs if job.startswith("deploy-hub:")), "")
block = re.search(r"^      exclude: \|.*\n((?:        \S.*\n)+)", hub, re.M)
excluded = block[1].split() if block else []
if sorted(excluded) != sorted(f"/{path}" for path in paths):
    sys.exit(f"   FAIL: deploy-hub in site.yml excludes {excluded}, the tools in family.yaml are {paths}")
subpaths = re.findall(r"^      subpath: (\S+)", "".join(jobs), re.M)
if len(subpaths) != 1 or subpaths[0] not in paths or "subpath:" in hub:
    sys.exit(f"   FAIL: site.yml deploys into {subpaths}, wanted the directory of kasapi alone")
print(f"   {len(paths)} tools, each with a sitemap, an entry in the JSON-LD and a line in the hub's exclude list")
PY

echo "== Accessibility"
a11y="checked"
accessible() {
  local status=0
  node "$shared/a11y-check.mjs" "$1" >"$work/a11y" 2>&1 || status=$?
  grep -v 'the page has no version picker$' "$work/a11y" || true
  case $status in
    0) ;;
    77) a11y="NOT checked" ;;
    *) if grep 'FAIL' "$work/a11y" | grep -qv 'the page has no version picker$' || ! grep -q 'reflow:' "$work/a11y"; then fail=1; fi ;;
  esac
}
if ! node -e 0 >/dev/null 2>&1; then
  a11y="NOT checked (no Node)"
  [[ "${A11Y:-}" == "require" ]] && fail=1
else
  accessible public
  cp -r public "$work/all"
  python3 - "$work/all/index.html" <<'PY'
import pathlib, re, sys
page = pathlib.Path(sys.argv[1])
text, n = re.subn(r"<style>@supports selector\(:has\(a\)\).*?</style>", "", page.read_text(), flags=re.S)
if n != 1:
    sys.exit("check.sh: the style element that hides the snippets is not where it was; adapt the line above")
page.write_text(text)
PY
  echo "   once more with all snippets shown"
  accessible "$work/all"
fi

if [[ $fail -ne 0 ]]; then echo "== FAIL"; exit 1; fi
echo "== PASS, accessibility $a11y"
