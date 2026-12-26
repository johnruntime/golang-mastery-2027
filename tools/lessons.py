#!/usr/bin/env python3
"""Keep lesson READMEs in sync with the code they show.

    python3 tools/lessons.py           # rewrite code and output blocks
    python3 tools/lessons.py --check   # fail if anything is stale or broken
"""
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
BLOCK = re.compile(r"<!-- (code|test|output) -->\n.*?<!-- end -->", re.S)
FENCE = re.compile(r"^```.*?^```|`[^`\n]*`", re.S | re.M)
LINK = re.compile(r"\]\((?!https?://|#|mailto:)([^)#]+)[^)]*\)")


def render(lesson: pathlib.Path) -> str:
    code = (lesson / "main.go").read_text()
    run = subprocess.run(["go", "run", "."], cwd=lesson, capture_output=True, text=True)
    if run.returncode != 0:
        sys.exit(f"{lesson}: go run failed\n{run.stderr}")

    def fill(match):
        kind = match.group(1)
        if kind == "output":
            lang, body = "text", run.stdout
        elif kind == "test":
            lang, body = "go", (lesson / "main_test.go").read_text()
        else:
            lang, body = "go", code
        return f"<!-- {kind} -->\n```{lang}\n{body.rstrip()}\n```\n<!-- end -->"

    return BLOCK.sub(fill, (lesson / "README.md").read_text())


def main() -> None:
    check = "--check" in sys.argv
    problems = []
    for source in sorted(ROOT.glob("0[1236]-*/*/main.go")):
        readme = source.parent / "README.md"
        new = render(source.parent)
        if new != readme.read_text():
            if check:
                problems.append(f"stale: {readme.relative_to(ROOT)}")
            else:
                readme.write_text(new)
    for doc in ROOT.rglob("*.md"):
        for target in LINK.findall(FENCE.sub("", doc.read_text())):
            if not (doc.parent / target).exists():
                problems.append(f"broken link in {doc.relative_to(ROOT)}: {target}")
    for test in ROOT.glob("exercises/*/*_test.go"):
        twin = ROOT / "solutions" / test.relative_to(ROOT / "exercises")
        if not twin.exists() or twin.read_text() != test.read_text():
            problems.append(f"exercise and solution tests differ: {test.parent.name}")
    if problems:
        sys.exit("\n".join(problems))
    print("lessons OK")


if __name__ == "__main__":
    main()
