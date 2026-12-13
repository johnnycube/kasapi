#!/usr/bin/env python3
"""Checks a built site: every link and anchor on it resolves, in every version, in the pages, in their Markdown and in
llms.txt, and every page has what a search result needs (one h1, a title, a description, a canonical address that
exists).

Usage: check-links.py [--next] DIRECTORY BASE_URL
       --next checks /next/ alone, in a build that has it (check.sh makes one): the pages of the coming release. A link
       to the notes of a release that is not out yet is listed there, not a failure
"""
import html
import json
import posixpath
import re
import sys
from pathlib import Path
from urllib.parse import unquote, urlsplit

arguments = [a for a in sys.argv[1:] if a != "--next"]
only_next = "--next" in sys.argv
root, base = Path(arguments[0]), arguments[1].rstrip("/") + "/"
prefix = urlsplit(base).path  # "/" or "/kasapi/"
host = urlsplit(base).netloc
part = prefix + "next/" if only_next else prefix
attribute = r"""\s{}\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>"']+))"""
A = re.compile(r"<(?:a|img|script|link|source)\b[^>]*>", re.I)
ID = re.compile(attribute.format("id"), re.I)
# Markdown: code, which has no links, then [text](address), [label]: address, and href and src of HTML.
CODE = re.compile(
    r"^[ \t>]*(?:[-*+][ \t]+|\d+[.)][ \t]+)?(`{3,}|~{3,})(?:(?!\1).)*?\n.*?^[ \t>]*\1[`~]*[ \t]*$|(?<!`)(`+)(?!`)(?:(?!\n[ \t]*\n).)+?(?<!`)\2(?!`)",
    re.S | re.M,
)
MARKDOWN = re.compile(
    r"""\]\(<?([^()\s<>]+(?:\([^()\s<>]*\)[^()\s<>]*)*)|^ {0,3}\[[^\]\n^][^\]\n]*\]:[ \t]*<?([^\s<>]+)|\s(?:href|src)=["']?([^\s"'<>]+)""", re.I | re.M
)
NOTES = re.compile(r"releases/v?(\d+)\.(\d+)\.(\d+)/?")
problems, checked, titles, outside, waiting = [], 0, {}, {}, set()


def get(tag, name):
    m = re.search(attribute.format(name), tag, re.I)
    return html.unescape(next(g for g in m.groups() if g is not None)) if m else None


def newest():
    """The newest release the docs know, as numbers."""
    data = Path(__file__).resolve().parent.parent / "versions" / "versions.json"
    patches = [v["patch"] for v in json.loads(data.read_text())] if data.exists() else []
    return max((tuple(map(int, patch.split("."))) for patch in patches), default=(0, 0, 0))


pages = {}
for path in sorted(root.rglob("*.html")):
    text = path.read_text(encoding="utf-8")
    url = prefix + path.relative_to(root).as_posix().removesuffix("index.html")
    pages[url] = (text, {html.unescape(next(g for g in m if g)) for m in ID.findall(text) if any(m)})
files = {prefix + p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file()}
folders = {p.name for p in root.iterdir() if p.is_dir()}


def resolve(url, link):
    """The path on this host and the anchor that a link names, or None for another host."""
    if re.match(r"[a-z][a-z0-9+.-]*:|//", link, re.I):
        parts = urlsplit(link)
        if parts.scheme not in ("", "http", "https") or parts.netloc != host:
            return None
        link = (parts.path or "/") + (f"#{parts.fragment}" if parts.fragment else "")
    target, _, fragment = link.partition("#")
    target = unquote(target.partition("?")[0])
    if not target:
        return url, unquote(fragment)
    if not target.startswith("/"):
        joined = posixpath.normpath(posixpath.join(posixpath.dirname(url + "x"), target))
        target = joined + "/" if target.endswith("/") and joined != "/" else joined
    return target, unquote(fragment)


def page_of(address):
    """The page whose Markdown this is: /docs/x.md belongs to /docs/x/, /docs/index.md to /docs/."""
    return address.removesuffix("index.md") if address.endswith("/index.md") else address.removesuffix(".md") + "/"


def check(url, link):
    global checked
    found = resolve(url, link)
    if found is None:
        return
    target, fragment = found
    if not target.startswith(prefix):
        # The same host, but not this site: another repository builds what is there.
        first = target.split("/")[1]
        if first in folders:
            problems.append(f"{url}: {link} leaves the site, which is under {prefix}; its own /{first}/ is meant?")
        else:
            outside[target] = outside.get(target, 0) + 1
        return
    checked += 1
    notes = NOTES.fullmatch(target[len(prefix):])
    if target in pages or (target.endswith(".md") and target in files):
        ids = pages.get(page_of(target) if target.endswith(".md") else target, ("", set()))[1]
        if fragment and fragment not in ids and fragment != "content":
            problems.append(f"{url}: {link}: no such anchor")
    elif only_next and notes and tuple(map(int, notes.groups())) > newest():
        waiting.add(target)
    elif target not in files and not (url.startswith(prefix + "oidc/") and target + "/" in pages):
        hint = " (a directory needs the trailing slash)" if target + "/" in pages else ""
        problems.append(f"{url}: {link}: no such page{hint}")


for url, (text, ids) in pages.items():
    if not url.startswith(part):
        continue
    body = re.sub(r"<script\b.*?</script>", lambda m: m[0][: m[0].index(">") + 1], text, flags=re.S | re.I)
    for tag in A.findall(body):
        link = get(tag, "href") or get(tag, "src")
        if link is not None and not link.startswith("data:"):
            check(url, link)
    # Not for search engines: a redirect, a page an app opens. Outside production every page says noindex.
    if re.search(r"""<meta[^>]*\bhttp-equiv=["']?refresh""", text, re.I) or url.endswith("404.html"):
        continue
    if not only_next and re.search(r"""<meta[^>]*\bcontent=["']?noindex""", text, re.I):
        continue
    if len(re.findall(r"<h1\b", text, re.I)) != 1:
        problems.append(f"{url}: {len(re.findall(r'<h1', text, re.I))} h1 headings")
    title = html.unescape((re.search(r"<title>(.*?)</title>", text, re.S | re.I) or ["", ""])[1]).strip()
    metas = {get(t, "name"): get(t, "content") for t in re.findall(r"<meta\b[^>]*>", text, re.I)}
    links = {get(t, "rel"): get(t, "href") for t in re.findall(r"<link\b[^>]*>", text, re.I)}
    description = (metas.get("description") or "").strip()
    canonical = links.get("canonical")
    own = canonical == base.rstrip("/") + url[len(prefix) - 1:]
    if not canonical or (canonical.startswith(base) and prefix + canonical[len(base):] not in pages):
        problems.append(f"{url}: canonical address {canonical!r} is not a page")
    elif own or only_next:  # not an older version's copy of a page; every page of next, which is the latest soon
        if "/releases/" not in url:
            if not 40 <= len(description) <= 170:
                problems.append(f"{url}: description has {len(description)} characters, wanted 40 to 170")
            if not title or len(title) > 70:
                problems.append(f"{url}: title has {len(title)} characters: {title!r}")
        for kind, value in (("title", title), ("description", description)):
            other = titles.setdefault((kind, value), url)
            if other != url:
                moved = re.match(r"v\d+\.\d+/", url[len(prefix):]) or re.match(r"v\d+\.\d+/", other[len(prefix):])
                hint = "; if the page moved, the old version's front matter needs canonical: with the new address" if moved else ""
                problems.append(f"{url}: same {kind} as {other}: {value!r}{hint}")

# The Markdown of the pages and llms.txt are read outside the site: their links are absolute.
markdown = 0
for path in sorted([*root.rglob("*.md"), *root.rglob("llms.txt")]):
    url = prefix + path.relative_to(root).as_posix()
    if not url.startswith(part) or (path.suffix == ".md" and page_of(url) not in pages):
        continue  # a file of the site that happens to be Markdown
    markdown += 1
    text = CODE.sub("", path.read_text(encoding="utf-8"))
    for link in (next(filter(None, groups)) for groups in MARKDOWN.findall(text)):
        if link.startswith("#"):
            if unquote(link[1:]) not in pages[page_of(url)][1]:
                problems.append(f"{url}: {link}: no such anchor")
        elif not re.match(r"[a-z][a-z0-9+.-]*:", link, re.I):
            problems.append(f"{url}: {link} is not an absolute address")
        else:
            check(url, link)
    for empty in re.findall(r"\[[^\]]*\]\(\s*\)", text):
        problems.append(f"{url}: {empty} names no address")
    if re.search(r"""\bclass=["']?[^"'>]*\bhx:""", text):
        problems.append(f"{url}: has the theme's HTML in it; the shortcode needs a variant for Markdown, <name>.markdown.md")

if not any(url.startswith(part) for url in pages):
    problems.append(f"no page in {root}{' under /next/' if only_next else ''}")
for problem in problems:
    print(f"   FAIL: {problem}")
if outside:
    print(f"   note: {sum(outside.values())} links leave {prefix} on the same host, not checked here: {', '.join(sorted(outside))}")
if waiting:
    print(f"   note: next links to notes that the coming release brings: {', '.join(sorted(waiting))}")
count = sum(url.startswith(part) for url in pages)
print(f"   {'next: ' if only_next else ''}{count} pages and {markdown} as Markdown, {checked} links and files on the site checked, {len(problems)} problems")
sys.exit(1 if problems else 0)
