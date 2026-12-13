#!/usr/bin/env python3
"""The generated part of content/docs/kascli-reference.md: every command of kascli with its flags, from its own --help.

    site/kascli-reference.py --write   # after a change of a command or a flag
    site/kascli-reference.py --check   # fails when the page and the binary differ; shared/check.sh runs it

It builds kascli from this repository and replaces what stands between the two markers. Needs Go.
"""

import argparse
import difflib
import pathlib
import re
import subprocess
import sys
import tempfile

SITE = pathlib.Path(__file__).resolve().parent
PAGE = SITE / "content/docs/kascli-reference.md"
BEGIN, END = "<!-- kascli:begin, written by kascli-reference.py -->\n", "<!-- kascli:end -->\n"
# In this order on the page. help is missing: it prints the same texts.
VERBS = ["get", "create", "update", "delete", "exec", "api-resources", "config", "completion", "version"]
FLAG = re.compile(r"^\s+(?:(?P<short>-\w), )?--(?P<name>[\w-]+)(?: (?P<type>\w+))?\s{2,}(?P<text>.*)$")


def section(text: str, title: str) -> list[str]:
    """The lines below "title:" in a help text."""
    lines = text.splitlines()
    if f"{title}:" not in lines:
        return []
    start = lines.index(f"{title}:") + 1
    end = next((i for i in range(start, len(lines)) if not lines[i].strip()), len(lines))
    return lines[start:end]


def cell(text: str) -> str:
    """Help text as Markdown for a table: flags and placeholders as code, so that nothing reads as HTML."""
    text = text.replace('(default "*")', "(default *)")
    text = re.sub(r"(?<![\w`])(--[a-z][\w-]*(?: \"\")?|<[^<>]+>(?::<[^<>]+>)*|\*/n|\*)(?![\w`])", r"`\1`", text)
    return text.replace("|", ", ")


def flags(lines: list[str]) -> list[str]:
    rows = []
    for line in lines:
        match = FLAG.match(line)
        if not match:
            sys.exit(f"kascli-reference.py: cannot read this line of a help text: {line!r}")
        if match["name"] == "help":
            continue
        short, value = (f"{match['short']}, " if match["short"] else ""), (f" {match['type']}" if match["type"] else "")
        rows.append(f"| `{short}--{match['name']}{value}` | {cell(match['text'])} |")
    return ["| Flag | Meaning |", "|---|---|", *rows, ""] if rows else []


def render(kascli: pathlib.Path) -> str:
    def run(*args: str) -> str:
        return subprocess.run([kascli, *args], check=True, capture_output=True, text=True, env={}).stdout

    out = []

    def command(path: list[str], level: int) -> None:
        text = run(*path, "--help")
        children = [line.split()[0] for line in section(text, "Available Commands")]
        usage = [line.strip() for line in section(text, "Usage") if not line.endswith("[command]")]
        options = section(text, "Flags")
        if path == ["completion"]:  # one command for each shell, all with the same flag
            usage = [f"kascli completion {'|'.join(children)} [flags]"]
            options, children = section(run(*path, children[0], "--help"), "Flags"), []
        out.extend([f"{'#' * level} kascli {' '.join(path)}", ""])
        summary = cell(text.split("\n", 1)[0]).replace(" (see api-resources)", "")
        out.extend([summary[0].upper() + summary[1:].rstrip(".") + ".", "", "```", *usage, "```", ""])
        out.extend(flags(options))
        for child in children:
            command([*path, child], level + 1)

    out.extend(["## Flags of every command", "", *flags(section(run("--help"), "Flags"))])
    out.extend(["## Resources and verbs", "", "| Resource | Short name | Verbs |", "|---|---|---|"])
    for line in run("api-resources", "--no-headers").splitlines():
        name, short, verbs = line.split()
        out.append(f"| `{name}` | {'' if short == '<none>' else f'`{short}`'} | {verbs.replace(',', ', ')} |")
    out.append("")
    for verb in VERBS:
        command([verb], 2)
    return "\n".join(out)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--write", action="store_true")
    mode.add_argument("--check", action="store_true")
    write = parser.parse_args().write

    with tempfile.TemporaryDirectory() as work:
        kascli = pathlib.Path(work) / "kascli"
        subprocess.run(["go", "build", "-o", kascli, "./cmd/kascli"], check=True, cwd=SITE.parent)
        generated = render(kascli)

    old = PAGE.read_text()
    head, rest = old.split(BEGIN)
    new = head + BEGIN + "\n" + generated + "\n" + END + rest.split(END)[1]
    if write:
        PAGE.write_text(new)
    elif new != old:
        sys.stdout.writelines(difflib.unified_diff(old.splitlines(True), new.splitlines(True), str(PAGE), "kascli --help"))
        sys.exit("The reference does not match kascli. Run site/kascli-reference.py --write.")


main()
