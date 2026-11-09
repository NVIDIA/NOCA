#!/usr/bin/env python3
"""Validate local Markdown links and stable anchors without third-party packages."""

from __future__ import annotations

import argparse
import re
import sys
import unicodedata
from pathlib import Path
from urllib.parse import unquote, urlsplit


LINK_RE = re.compile(r"!?\[[^\]]*\]\(([^)]+)\)")
EXPLICIT_ANCHOR_RE = re.compile(
    r"<a\s+(?:id|name)\s*=\s*(['\"])([^'\"]+)\1\s*>\s*</a>", re.IGNORECASE
)
HEADING_RE = re.compile(r"^#{1,6}\s+(.+?)\s*#*\s*$")
SCHEME_RE = re.compile(r"^[A-Za-z][A-Za-z0-9+.-]*:")


def github_slug(value: str) -> str:
    """Return the common GitHub-style slug for an ATX heading."""
    value = re.sub(r"<[^>]+>", "", value)
    value = re.sub(r"[`*_~]", "", value)
    value = unicodedata.normalize("NFKC", value).strip().lower()
    value = "".join(
        ch for ch in value if ch.isalnum() or ch in {" ", "-", "_"}
    )
    return re.sub(r"[\s-]+", "-", value).strip("-")


def document_anchors(path: Path) -> tuple[set[str], list[str]]:
    text = path.read_text(encoding="utf-8")
    anchors: set[str] = set()
    errors: list[str] = []

    for match in EXPLICIT_ANCHOR_RE.finditer(text):
        anchor = match.group(2)
        if anchor in anchors:
            line = text.count("\n", 0, match.start()) + 1
            errors.append(f"{path}:{line}: duplicate explicit anchor #{anchor}")
        anchors.add(anchor)

    generated_counts: dict[str, int] = {}
    fence: str | None = None
    for line in text.splitlines():
        stripped = line.lstrip()
        if stripped.startswith("```") or stripped.startswith("~~~"):
            marker = stripped[:3]
            if fence is None:
                fence = marker
            elif marker == fence:
                fence = None
            continue
        if fence is not None:
            continue
        match = HEADING_RE.match(line)
        if not match:
            continue
        base = github_slug(match.group(1))
        if not base:
            continue
        count = generated_counts.get(base, 0)
        generated_counts[base] = count + 1
        anchors.add(base if count == 0 else f"{base}-{count}")

    return anchors, errors


def link_target(raw: str) -> str:
    target = raw.strip()
    if target.startswith("<") and ">" in target:
        return target[1 : target.index(">")]
    # Drop an optional Markdown title from ordinary targets.
    return re.split(r"\s+[\"']", target, maxsplit=1)[0]


def validate(root: Path) -> list[str]:
    markdown = sorted(
        path for path in root.rglob("*.md") if ".git" not in path.parts
    )
    anchor_cache: dict[Path, set[str]] = {}
    errors: list[str] = []

    for path in markdown:
        anchors, anchor_errors = document_anchors(path)
        anchor_cache[path.resolve()] = anchors
        errors.extend(anchor_errors)

    for source in markdown:
        text = source.read_text(encoding="utf-8")
        for match in LINK_RE.finditer(text):
            target = link_target(match.group(1))
            if not target:
                continue
            line = text.count("\n", 0, match.start()) + 1
            if target.lower().startswith("file:"):
                errors.append(f"{source}:{line}: machine-specific URI: {target}")
                continue
            if SCHEME_RE.match(target):
                continue
            if target.startswith("~"):
                errors.append(f"{source}:{line}: machine-specific path: {target}")
                continue

            parts = urlsplit(target)
            decoded_path = unquote(parts.path)
            fragment = unquote(parts.fragment)
            if decoded_path.startswith("/"):
                errors.append(f"{source}:{line}: absolute local path: {target}")
                continue

            destination = (
                source if not decoded_path else (source.parent / decoded_path)
            ).resolve()
            if not destination.exists():
                errors.append(f"{source}:{line}: missing local target: {target}")
                continue

            if fragment and destination.suffix.lower() == ".md":
                anchors = anchor_cache.get(destination)
                if anchors is None:
                    anchors, anchor_errors = document_anchors(destination)
                    anchor_cache[destination] = anchors
                    errors.extend(anchor_errors)
                if fragment not in anchors:
                    errors.append(
                        f"{source}:{line}: missing anchor #{fragment} in {decoded_path or source.name}"
                    )

    return errors


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", nargs="?", default=".", type=Path)
    args = parser.parse_args()
    root = args.root.resolve()
    errors = validate(root)
    if errors:
        print("Documentation link validation failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1
    markdown_count = sum(
        1 for path in root.rglob("*.md") if ".git" not in path.parts
    )
    print(f"Documentation links valid across {markdown_count} Markdown files.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
