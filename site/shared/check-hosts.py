#!/usr/bin/env python3
"""Checks that nothing in the built site is loaded from another host: what HTML, CSS, SVG and scripts name as a source.
Links that a reader has to follow are no such thing. What a script puts together while it runs is not seen here;
a11y-check.mjs records the requests of a browser for that.

Usage: check-hosts.py DIRECTORY BASE_URL
"""
import re
import sys
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import urljoin, urlsplit

root, base = Path(sys.argv[1]), sys.argv[2].rstrip("/") + "/"
own = urlsplit(base).netloc.lower()
# <link> with nothing but these is never fetched; "alternate stylesheet" is.
QUIET = {"canonical", "alternate", "author", "license", "me"}
# Attributes that load something or send something, on any element.
LOADING = {"src", "poster", "action", "formaction", "ping", "background"}
REMOTE = r"""(?:https?:|wss?:)?[/\\]{2}[^"'`\s)]+"""
CSS = [
    re.compile(rf"""@import\s+(?:url\(\s*)?["']?({REMOTE})""", re.I),
    re.compile(rf"""\b(?:url|src)\(\s*["']?({REMOTE})""", re.I),
]
IMAGE_SET = re.compile(r"image-set\(((?:[^()]|\([^()]*\))*)\)", re.I)
QUOTED = re.compile(rf"""["']({REMOTE})["']""", re.I)
SCRIPT = [
    re.compile(rf"""\b(?:fetch|import|importScripts|open|sendBeacon|WebSocket|EventSource|Worker|SharedWorker|Request|Image)\s*\([^()]*?["'`]({REMOTE})["'`]"""),
    re.compile(rf"""\b(?:import|from)\s*["']({REMOTE})["']"""),
    re.compile(rf"""\.(?:src|srcset|action)\s*=\s*["'`]({REMOTE})["'`]"""),
]
found, files = [], 0


def remote(url):
    """Whether a browser would ask another host for this address. Tabs and line ends in it do not count, \\ is /."""
    url = re.sub(r"[\t\r\n]", "", url).strip().replace("\\", "/")
    try:
        parts = urlsplit(urljoin(base, url))
        return parts.scheme in ("http", "https", "ws", "wss", "ftp") and parts.netloc.lower() != own
    except ValueError:
        return True


def css(text):
    text = re.sub(r"/\*.*?\*/", " ", text, flags=re.S)
    for pattern in CSS:
        yield from pattern.findall(text)
    for inside in IMAGE_SET.findall(text):
        yield from QUOTED.findall(inside)


def script(text):
    for pattern in SCRIPT:
        yield from pattern.findall(text)


def candidates(srcset):
    """The addresses of a srcset: "a.png 1x, b.png 2x". A comma inside an address is not followed by a space."""
    return [part.split()[0] for part in re.split(r",\s+|,(?=https?:|//)", srcset) if part.split()]


class Page(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.urls, self.inside, self.text = [], None, ""

    def handle_starttag(self, tag, attributes):
        a = {name: value or "" for name, value in attributes}
        take = lambda what, *urls: self.urls.extend((f"<{tag} {what}>", url) for url in urls)
        for name, value in a.items():
            if name in LOADING:
                take(name, value)
            elif name in ("srcset", "imagesrcset"):
                take(name, *candidates(value))
            elif name == "style":
                take(name, *css(value))
            elif name.startswith("on"):
                take(name, *script(value))
            elif name == "srcdoc":
                take(name, *(url for _, url in page(value)))
        href = a.get("href") or a.get("xlink:href") or ""
        if tag == "link" and not (a.get("rel", "").split() and set(a["rel"].lower().split()) <= QUIET):
            take(f"rel={a.get('rel')}", href)
        elif tag in ("base", "use", "image", "feimage", "script"):
            take("href", href)
        elif tag == "object":
            take("data", a.get("data", ""))
        elif tag == "meta" and a.get("http-equiv", "").lower() == "refresh":
            target = re.search(r"url\s*=\s*[\"']?([^\"']+)", a.get("content", ""), re.I)
            take("refresh", *([target[1]] if target else []))
        if tag in ("style", "script"):
            self.inside, self.text, self.kind = tag, "", a.get("type", "")

    def handle_data(self, data):
        if self.inside:
            self.text += data

    def handle_endtag(self, tag):
        if tag == self.inside:
            if tag == "style":
                self.urls += [("<style>", url) for url in css(self.text)]
            elif "json" not in self.kind:
                self.urls += [("<script>", url) for url in script(self.text)]
            self.inside = None


def page(text):
    parser = Page()
    parser.feed(text)
    parser.close()
    return parser.urls


for path in sorted(root.rglob("*")):
    if path.suffix not in (".html", ".svg", ".css", ".js", ".mjs", ".webmanifest") or not path.is_file():
        continue
    files += 1
    text = path.read_text(encoding="utf-8", errors="replace")
    if path.suffix in (".html", ".svg"):
        urls = page(text)
    elif path.suffix == ".css":
        urls = [("css", url) for url in css(text)]
    elif path.suffix == ".webmanifest":
        urls = [("manifest", url) for url in re.findall(r'"(?:src|start_url|scope)"\s*:\s*"([^"]+)"', text)]
    else:
        urls = [("script", url) for url in script(text)]
    found += [f"{path.relative_to(root)}: {what} {url}" for what, url in urls if remote(url)]

for line in dict.fromkeys(found):
    print(f"   FAIL: {line}")
print(f"   {files} files, {len(set(found))} sources on another host")
sys.exit(1 if found else 0)
