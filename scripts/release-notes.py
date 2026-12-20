#!/usr/bin/env python3
"""Print the CHANGELOG.md section of a release, for its release notes.

The release workflow passes the output to GoReleaser (--release-notes), so
the release page shows what CHANGELOG.md says rather than a list of
commits. Exits 1 when CHANGELOG.md has no section for the version.

Usage:
    ./scripts/release-notes.py <version> [CHANGELOG.md]
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

CHANGELOG_PATH = Path(__file__).resolve().parent.parent / "CHANGELOG.md"


def section(text: str, version: str) -> str | None:
    """Return the body of the `## [version]` section, without its heading."""
    heading = re.compile(r"^## \[" + re.escape(version) + r"\]", re.MULTILINE)
    match = heading.search(text)
    if match is None:
        return None
    start = text.index("\n", match.end()) + 1
    # The section ends at the next release heading or at the link
    # references at the bottom of the file.
    end = re.compile(r"^(## \[|\[[^\]]+\]: )", re.MULTILINE).search(text, start)
    body = text[start : end.start() if end else len(text)]
    return body.strip() + "\n"


def main() -> int:
    if len(sys.argv) < 2:
        print(__doc__, file=sys.stderr)
        return 2
    version = sys.argv[1].lstrip("v")
    path = Path(sys.argv[2]) if len(sys.argv) > 2 else CHANGELOG_PATH
    body = section(path.read_text(), version)
    if body is None:
        print(f"{path.name} has no section for {version}", file=sys.stderr)
        return 1
    sys.stdout.write(body)
    return 0


if __name__ == "__main__":
    sys.exit(main())
