#!/usr/bin/env python3
"""Check Markdown terminal examples without running the documented commands."""

from pathlib import Path
import re
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
FENCE = re.compile(r"^```(bash|sh|zsh|fish|shell|console)[ \t]*\n(.*?)^```[ \t]*$", re.M | re.S)
LABELS = {"sh": "Bash / Zsh · Fish", "bash": "Bash / Zsh", "fish": "Fish"}
TARGETS = {"sh": ("bash", "zsh", "fish"), "bash": ("bash", "zsh"), "fish": ("fish",)}
PARSERS = {"bash": ["bash", "--noprofile", "--norc", "-n"],
           "zsh": ["zsh", "-fn"], "fish": ["fish", "--no-config", "-n"]}


# 检查文档里的终端命令示例，确保读者能找到与当前 Shell 匹配的写法。
def check(path, issues):
    source = path.read_text(encoding="utf-8")
    previous = None
    samples = 0
    for match in FENCE.finditer(source):
        lang, body = match.groups()
        where = f"{path.relative_to(ROOT)}:{source.count(chr(10), 0, match.start()) + 1}"
        if lang not in LABELS:
            issues.append(f"{where} use sh for shared examples or a bash/fish pair")
            continue
        if not source[:match.start()].endswith(f"**{LABELS[lang]}**\n\n"):
            issues.append(f"{where} missing label '{LABELS[lang]}'")
        if previous is not None or lang == "fish":
            if previous is None or lang != "fish" or source[previous:match.start()].strip() != "**Fish**":
                issues.append(f"{where} expected adjacent Bash / Zsh and Fish blocks")
        previous = match.end() if lang == "bash" else None
        samples += lang != "fish"
        for name in TARGETS[lang]:
            result = subprocess.run(PARSERS[name], input=body, text=True, capture_output=True)
            if result.returncode:
                issues.append(f"{where} {name}: {result.stderr.strip()}")
    if previous is not None:
        issues.append(f"{path.relative_to(ROOT)} missing Fish alternative")
    return samples


def main():
    missing = [name for name in PARSERS if not shutil.which(name)]
    if missing:
        sys.exit("Install these shells first: " + ", ".join(missing))
    paths = subprocess.check_output(["git", "ls-files", "-z", "--", "*.md"], cwd=ROOT)
    issues = []
    total = sum(check(ROOT / p.decode(), issues) for p in paths.split(b"\0") if p)
    if issues:
        sys.exit("\n".join(issues))
    print(f"Validated {total} command examples in Bash, Zsh and Fish.")


if __name__ == "__main__":
    main()
