#!/usr/bin/env python3
"""The versions of the site: one directory per minor release under versions/.

  versions.py cut X.Y.Z [--date YYYY-MM-DD] [--from REF] [--docs]
                         record the release X.Y.Z. For a new minor, copy content/ (next) to versions/vX.Y/content and
                         make it the latest. For a patch of a minor that is there, change only its label and date, and
                         copy the pages again when --docs is given. --from takes them from a git ref (a tag); pages
                         of a version older than the newest can only come from there. Without --date it is today's,
                         or, for a patch that is recorded already, the one recorded
  versions.py config     write the generated blocks of hugo.yaml from versions/versions.json
  versions.py check      fail when those blocks or the directories do not fit versions/versions.json
  versions.py labels     take the newest patch of every version, and its date, from the git tags vX.Y.Z. The deploy runs
                         it, so a patch release needs no commit for the site. Fails, so that nothing is deployed, when
                         the docs and the tags do not fit: a release without docs, docs of a release that has no tag
                         yet, or a checkout older than the newest release

content/ is next, the pages of the coming release: `hugo server` shows them at /next/, the built site never has them.
So the docs always describe a released version, also when the site is deployed from main between two releases. The newest
version is at the root of the site, the older ones are under /vX.Y/, without their home page. To correct a released
page, edit it in versions/vX.Y/content, and in content/ where next says the same.

content/releases and content/versions.md are about all versions; they are not copied and always taken from content/.

The same file in every repository that has such a site; see README.md beside it.
"""
import argparse
import datetime
import io
import json
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path

SITE = Path(__file__).resolve().parent.parent
CONFIG = SITE / "hugo.yaml"
PRODUCTION = SITE / "config" / "production" / "hugo.yaml"
VERSIONS = SITE / "versions"
DATA = VERSIONS / "versions.json"
NUMBER = r"(0|[1-9][0-9]*)"
RELEASE = re.compile(rf"v?{NUMBER}\.{NUMBER}\.{NUMBER}")
# {{< screenshot src="<module>/<rest>" >}}: goldens of an app, kept in <repository>/<module>/screenshots/<rest>.
# Other pictures lie beside the page that shows them and are copied with it.
SCREENSHOT = re.compile(r'\{\{<\s*screenshot\b[^>]*?\bsrc="([^"/]+)/([^"]+)"')
# shot: <module>/<rest> in front matter: the same, without "-light.png" and "-dark.png".
SHOT = re.compile(r'^[ \t-]*shot:\s*["\']?([^\s"\'/]+)/([^\s"\']+)', re.M)
COMMON = ("releases", "versions.md")

PRODUCTION_TEXT = """\
# The built site: next (content/, the pages of the coming release) is not part of it. Written by shared/versions.py.
cascade:
  - build: { render: never, list: never, publishResources: false }
    target: { sites: { matrix: { versions: [next] } } }
"""


def fail(message):
    sys.exit(f"versions.py: {message}")


def key(name):
    return tuple(int(part) for part in name.removeprefix("v").split("."))


def load():
    if not DATA.exists():
        return []
    return sorted(json.loads(DATA.read_text()), key=lambda v: key(v["name"]), reverse=True)


def save(versions):
    DATA.write_text("[\n" + ",\n".join("  " + json.dumps(v) for v in versions) + "\n]\n")


def blocks(versions):
    names = [v["name"] for v in versions]
    if not names:
        fail("versions/versions.json lists no version; run `versions.py cut X.Y.Z` first")
    latest, older = names[0], names[1:]
    top = [f"defaultContentVersion: {latest} # the latest release, at the root of the site", "versions:"]
    top += [f"  {name}: {{ weight: {i} }}" for i, name in enumerate(names, start=1)]
    top += ["  next: { weight: 1000 }"]  # last: Hugo writes robots.txt for the first version only

    def mount(source, name, target="content", files=""):
        return f"    - {{ source: {source}, target: {target}{files}, sites: {{ matrix: {{ versions: [{name}] }} }} }}"

    hidden = ', files: ["! releases/**", "! versions.md"]'
    mounts = [mount("content", "next", files=hidden), mount(f"versions/{latest}/content", latest)]
    mounts += [mount(f"content/{name}", latest, f"content/{name}") for name in COMMON if (SITE / "content" / name).exists()]
    for name in older:
        mounts += [mount(f"versions/{name}/content", name, files=', files: ["! _index.md"]'), mount("shared/version-home", name)]
    return {"versions": top, "version-mounts": mounts}


def render(text, versions):
    for name, lines in blocks(versions).items():
        pattern = re.compile(rf"^( *)# {name}:begin[^\n]*\n.*?^ *# {name}:end$", re.M | re.S)
        if not pattern.search(text):
            fail(f"hugo.yaml has no `# {name}:begin` … `# {name}:end` block")
        text = pattern.sub(
            lambda m: f"{m[1]}# {name}:begin (written by shared/versions.py, do not edit)\n" + "\n".join(lines) + f"\n{m[1]}# {name}:end", text
        )
    return text


def write_config(versions):
    CONFIG.write_text(render(CONFIG.read_text(), versions))
    PRODUCTION.parent.mkdir(parents=True, exist_ok=True)
    PRODUCTION.write_text(PRODUCTION_TEXT)


def git(*arguments, **options):
    """Standard output of a git command in this repository, or None when it fails."""
    done = subprocess.run(["git", "-C", SITE, *arguments], capture_output=True, **options)
    return done.stdout if done.returncode == 0 else None


def snapshot(source, target):
    """Copy the pages and the goldens they show. source is a site/ directory, with the repository around it."""
    content = source / "content"
    if not content.is_dir():
        fail(f"no pages to copy: {source.name}/content does not exist there")
    shutil.copytree(content, target / "content", ignore=lambda folder, names: COMMON if Path(folder) == content else [])
    for page in (target / "content").rglob("*.md"):
        text = page.read_text()
        wanted = SCREENSHOT.findall(text)
        wanted += [(module, f"{rest}-{theme}.png") for module, rest in SHOT.findall(text) for theme in ("light", "dark")]
        for module, rest in wanted:
            picture = source.parent / module / "screenshots" / rest
            if not picture.exists():
                fail(f"{page.relative_to(target)}: no picture {module}/screenshots/{rest}; nothing was changed")
            copy = target / "screenshots" / module / rest
            copy.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(picture, copy)


def snapshot_of(ref, target):
    """snapshot() of a git ref."""
    if git("rev-parse", "--verify", "--quiet", "--end-of-options", f"{ref}^{{commit}}") is None:
        fail(f"--from {ref}: no such tag or commit here (a shallow clone has no tags); nothing was changed")
    repository = Path(git("rev-parse", "--show-toplevel", text=True).strip())
    with tempfile.TemporaryDirectory() as work:
        with tarfile.open(fileobj=io.BytesIO(git("-C", repository, "archive", f"{ref}^{{commit}}"))) as tar:
            tar.extractall(work, filter="data")
        snapshot(Path(work) / SITE.relative_to(repository), target)


def cut(args):
    match = RELEASE.fullmatch(args.release)
    if not match:
        fail(f"{args.release!r} is not a release X.Y.Z (numbers without leading zeros)")
    if args.date is not None and not valid_date(args.date):
        fail(f"--date {args.date!r} is not a date YYYY-MM-DD")
    patch = ".".join(match.groups())
    name = f"v{match[1]}.{match[2]}"
    versions = load()
    entry = next((v for v in versions if v["name"] == name), None)
    if entry and key(entry["patch"]) > key(patch):
        fail(f"{name} already documents {entry['patch']}")
    if entry and args.ref and not args.docs:
        fail(f"{name} has its pages already, and --from alone does not change them: add --docs to replace them by those of {args.ref}")
    copied = entry is None or args.docs
    if copied and not args.ref and versions and key(name) < key(versions[0]["name"]):
        fail(f"{name} is older than {versions[0]['name']}, and content/ is the release after that: name the tag its pages come from, --from v{patch}")
    recorded = entry["date"] if entry and entry["patch"] == patch else datetime.date.today().isoformat()
    versions = [v for v in versions if v["name"] != name] + [{"name": name, "patch": patch, "date": args.date or recorded}]
    versions.sort(key=lambda v: key(v["name"]), reverse=True)
    render(CONFIG.read_text(), versions)  # fails before anything is written
    if copied:
        # Beside the target, so that the new pages take the place of the old ones in one step, when they are complete.
        VERSIONS.mkdir(exist_ok=True)
        with tempfile.TemporaryDirectory(dir=VERSIONS, prefix=".cut-") as work:
            fresh, target = Path(work) / "new", VERSIONS / name
            fresh.mkdir()
            if args.ref:
                snapshot_of(args.ref, fresh)
            else:
                snapshot(SITE, fresh)
            if target.exists():
                target.rename(Path(work) / "old")
            fresh.rename(target)
    save(versions)
    write_config(versions)
    print(f"{name} documents {patch}" + (f", pages copied from {args.ref or 'content/'}" if copied else "; its pages are unchanged (--docs copies them again)"))


def valid_date(text):
    try:
        return datetime.date.fromisoformat(text).isoformat() == text
    except ValueError:
        return False


def check():
    versions = load()
    if CONFIG.read_text() != render(CONFIG.read_text(), versions) or not PRODUCTION.exists() or PRODUCTION.read_text() != PRODUCTION_TEXT:
        fail("hugo.yaml or config/production/hugo.yaml is stale: run `shared/versions.py config`")
    listed = {v["name"] for v in versions}
    present = {p.name for p in VERSIONS.iterdir() if p.is_dir()}
    if listed != present:
        fail(f"versions/ and versions.json differ: {', '.join(sorted(listed ^ present))}")
    for v in versions:
        if not RELEASE.fullmatch(v["patch"]) or not v["patch"].startswith(v["name"].removeprefix("v") + "."):
            fail(f"versions.json: {v['patch']} is no release of {v['name']}")
        if not valid_date(v["date"]):
            fail(f"versions.json: {v['date']!r} is not a date YYYY-MM-DD")


def labels():
    versions = load()
    if not versions:
        fail("versions/versions.json lists no version; run `versions.py cut X.Y.Z` first")
    listing = git("for-each-ref", "--format=%(refname:strip=2) %(creatordate:short)", "refs/tags/v*", text=True) or ""
    tags = [line.split() for line in listing.splitlines()]
    tags = sorted(((key(tag), tag, date) for tag, date in tags if RELEASE.fullmatch(tag)), reverse=True)  # no v1.0.0-rc.1
    if not tags:
        fail("no tag vX.Y.Z here; a shallow clone has none (checkout with fetch-depth: 0)")
    newest, newest_tag, _ = tags[0]
    if newest[:2] > key(versions[0]["name"]):
        here = sorted((key(tag), tag) for tag in (git("tag", "--points-at", "HEAD", text=True) or "").split() if RELEASE.fullmatch(tag))
        if here and here[-1][0][:2] < newest[:2]:
            fail(f"{here[-1][1]} is a patch of an older minor, and this checkout has no docs of {newest_tag}: deploying it would take them off "
                 "the site. Nothing is wrong with the release. Put its notes, and what it changes in versions/, on main and run the workflow "
                 "there by hand; see \"A patch of an older minor\" in site/shared/README.md")
        if git("merge-base", "--is-ancestor", newest_tag, "HEAD") is None:
            fail(f"this checkout is older than {newest_tag} and has no docs of it: deploy from main, or from that tag")
        fail(f"the docs do not know {newest_tag}: run `site/shared/versions.py cut {newest_tag[1:]}` and commit it")
    for version in versions:
        tagged = next((tag for tag in tags if tag[0][:2] == key(version["name"])), None)
        if not tagged or tagged[0] < key(version["patch"]):
            fail(f"versions/versions.json has {version['patch']}, but there is no tag v{version['patch']} yet. Between the release commit and its "
                 "tag nothing can be deployed, or the site would describe a release that is not out. Push the tag; that deploys the site")
        version["patch"], version["date"] = ".".join(map(str, tagged[0])), tagged[2]
    save(versions)
    print(", ".join(f"{v['name']}: {v['patch']} ({v['date']})" for v in versions))


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest="command", required=True)
    c = commands.add_parser("cut")
    c.add_argument("release")
    c.add_argument("--date")
    c.add_argument("--from", dest="ref")
    c.add_argument("--docs", action="store_true")
    commands.add_parser("config")
    commands.add_parser("check")
    commands.add_parser("labels")
    args = parser.parse_args()
    if args.command == "cut":
        cut(args)
    elif args.command == "config":
        write_config(load())
    elif args.command == "check":
        check()
    else:
        labels()


if __name__ == "__main__":
    main()
