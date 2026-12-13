#!/usr/bin/env python3
"""Checks that a site under a path is deployed into that path.

Sites of several repositories can share a host, each under a path of its own (https://host/kasapi/). Their deploys run
`rsync --delete` from the host's root directory. One without the right `subpath` would remove the other sites, and so
would a deploy-static-page.yaml older than v12, which does not know that input and ignores it. For a site at the root of
its host there is nothing to check.

Usage: check-deploy.py BASE_URL      reads .gitea/workflows/ of the repository around it
"""
import re
import sys
from pathlib import Path, PurePosixPath
from urllib.parse import urlsplit

SITE = Path(__file__).resolve().parent.parent
FIRST = 12  # the first version of deploy-static-page.yaml with subpath and exclude
wanted = urlsplit(sys.argv[1]).path.strip("/")
if not wanted:
    sys.exit(0)


def value(block, name):
    """The value of `name:` in some lines of YAML; of a block (`name: |`) its lines."""
    m = re.search(rf"^([ \t-]*){name}:[ \t]*(.*)$", block, re.M)
    if not m:
        return ""
    text = re.sub(r"(^|\s)#.*", "", m[2]).strip()
    if text[:1] in ("|", ">"):
        depth, lines = len(m[1]), []
        for line in block[m.end():].splitlines()[1:]:
            if line.strip() and len(line) - len(line.lstrip()) <= depth:
                break
            lines.append(line.strip())
        return "\n".join(lines).strip()
    return text.strip("\"'")


def jobs(text):
    """(name, lines) of every job of a workflow."""
    text = "\n".join(line for line in text.splitlines() if not line.lstrip().startswith("#"))
    body = re.search(r"^jobs:[^\n]*\n((?:[ \t]+[^\n]*(?:\n|$)|\n)*)", text, re.M)
    if not body:
        return
    indent = re.match(r"\n*([ \t]+)", body[1])[1]
    starts = list(re.finditer(rf"^{indent}([\w-]+):[^\n]*$", body[1], re.M))
    for start, end in zip(starts, [*starts[1:], None]):
        yield start[1], body[1][start.end(): end.start() if end else None]


problems, found, deploys = [], [], 0
for path in sorted([*SITE.parent.glob(".gitea/workflows/*.yml"), *SITE.parent.glob(".gitea/workflows/*.yaml")]):
    blocks = list(jobs(path.read_text()))
    # Which directory an artifact holds, from the steps that upload one.
    artifacts = {}
    for _, block in blocks:
        for step in re.split(r"^\s*- ", block, flags=re.M):
            if re.search(r"uses:\s*\S*upload-artifact@", step):
                # The step may have a name of its own; the artifact's is under `with:`.
                inputs = step[step.index("with:"):] if "with:" in step else step
                artifacts[value(inputs, "name") or "artifact"] = str(PurePosixPath(value(inputs, "path") or "."))
    for name, block in blocks:
        uses = re.search(r"uses:\s*\S*/deploy-static-page\.ya?ml@(\S+)([^\n]*)", block)
        if not uses:
            continue
        deploys += 1
        where = f"{path.relative_to(SITE.parent)}, job {name}"
        subpath = value(block, "subpath").strip("/")
        held = artifacts.get(value(block, "artifact-name"))
        if held == f"{SITE.name}/public":
            # v12, v12.1, or a commit with the version in a comment behind it
            version = re.match(r"v?(\d+)(?:\.\d+)*$", uses[1]) or re.search(r"#\s*v(\d+)\b", uses[2])
            if not version or int(version[1]) < FIRST:
                problems.append(f"{where}: deploy-static-page.yaml@{uses[1]} is not known to have subpath; it needs v{FIRST} or newer")
            if subpath != wanted:
                problems.append(f"{where}: subpath is {subpath + '/' if subpath else 'missing'}, but baseURL has /{wanted}/: rsync --delete would run in the wrong directory")
            found.append(where)
        elif held is None:
            problems.append(f"{where}: no step of this file uploads its artifact {value(block, 'artifact-name')!r}, so it is unknown what it deploys")
        elif not subpath and f"/{wanted}/" not in value(block, "exclude").split():
            problems.append(f"{where}: deploys {held}/ to the root of the host and does not exclude /{wanted}/: rsync --delete would remove this site")

if deploys and not found and not problems:
    problems.append(f"no deploy job in .gitea/workflows/ takes {SITE.name}/public/")
for problem in problems:
    print(f"   FAIL: {problem}")
if not problems:
    print(f"   /{wanted}/: {', '.join(found)}" if found else f"   /{wanted}/: no deploy job in .gitea/workflows/")
sys.exit(1 if problems else 0)
