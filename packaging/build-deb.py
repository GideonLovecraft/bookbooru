#!/usr/bin/env python3
"""Build a Debian package for Bookbooru from a Linux amd64 binary.

Usage:
    python3 packaging/build-deb.py [path-to-linux-binary]

The default binary is dist/v<version>/bookbooru-linux-amd64. The package is
written to dist/v<version>/bookbooru-v<version>-linux-amd64.deb. This script
only needs Python 3's standard library, so it also works while cross-builds
run on Windows.
"""

from __future__ import annotations

import hashlib
import io
import sys
import tarfile
import time
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
REPO = (ROOT / "REPOSITORY.md").read_text(encoding="utf-8").strip()
VERSION = (ROOT / "VERSION.md").read_text(encoding="utf-8").strip().removeprefix("v")
ARCH = "amd64"
MAINTAINER = "GideonLovecraft <67388368+GideonLovecraft@users.noreply.github.com>"
APP = "bookbooru"


def load_lines(path: Path) -> str:
    return path.read_text(encoding="utf-8").replace("\r\n", "\n").replace("\r", "\n")


def copyright_text() -> str:
    header = (
        "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n"
        "Upstream-Name: Bookbooru\n"
        f"Upstream-Contact: {MAINTAINER}\n"
        f"Source: {REPO}\n"
        "Files: *\n"
        "Copyright: 2026 GideonLovecraft and contributors\n"
        "License: AGPL-3.0\n"
    )
    license_text = load_lines(ROOT / "LICENSE")
    return header + "".join(" " + line if line else " \n" for line in license_text.splitlines(keepends=True))


def tar_bytes(files: dict[str, tuple[bytes, int]]) -> bytes:
    """Create a compressed tar with dirs, uid/gid 0 and Unix modes."""
    out = io.BytesIO()
    with tarfile.open(fileobj=out, mode="w:xz", format=tarfile.GNU_FORMAT) as tf:
        dirs: set[str] = set()
        for path in files:
            parts = path.split("/")
            for i in range(1, len(parts)):
                dirs.add("/".join(parts[:i]))
        now = int(time.time())
        for d in sorted(dirs):
            info = tarfile.TarInfo("./" + d)
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            info.uid = info.gid = 0
            info.uname = info.gname = "root"
            info.mtime = now
            tf.addfile(info)
        for path, (data, mode) in sorted(files.items()):
            info = tarfile.TarInfo("./" + path)
            info.size = len(data)
            info.mode = mode
            info.uid = info.gid = 0
            info.uname = info.gname = "root"
            info.mtime = now
            tf.addfile(info, io.BytesIO(data))
    return out.getvalue()


def ar_member(name: str, data: bytes) -> bytes:
    # The ar format stores regular member names with a trailing slash.
    header = f"{name + '/':<16}{int(time.time()):<12}{0:<6}{0:<6}{'100644':<8}{len(data):<10}`\n".encode("ascii")
    return header + data + (b"\n" if len(data) % 2 else b"")


def main() -> int:
    binary = Path(sys.argv[1]) if len(sys.argv) > 1 else ROOT / "dist" / f"v{VERSION}" / "bookbooru-linux-amd64"
    if not binary.is_file():
        print(f"Linux binary not found: {binary}", file=sys.stderr)
        return 1

    files: dict[str, tuple[bytes, int]] = {
        "usr/bin/bookbooru": (binary.read_bytes(), 0o755),
        "usr/share/applications/bookbooru.desktop": ((ROOT / "packaging" / "linux" / "bookbooru.desktop").read_bytes(), 0o644),
        "usr/share/icons/hicolor/128x128/apps/bookbooru.png": ((ROOT / "web" / "static" / "appicon.png").read_bytes(), 0o644),
        "usr/share/icons/hicolor/192x192/apps/bookbooru.png": ((ROOT / "web" / "static" / "icon-192.png").read_bytes(), 0o644),
        "usr/share/doc/bookbooru/README.md": ((ROOT / "README.md").read_bytes(), 0o644),
        "usr/share/doc/bookbooru/LICENSE": ((ROOT / "LICENSE").read_bytes(), 0o644),
        "usr/share/doc/bookbooru/copyright": (copyright_text().encode("utf-8"), 0o644),
    }
    installed_size = sum(len(data) for data, _ in files.values()) // 1024 + 1
    md5sums = "".join(
        f"{hashlib.md5(data).hexdigest()}  {path}\n" for path, (data, _) in sorted(files.items())
    )

    control = (
        f"Package: {APP}\n"
        f"Version: {VERSION}\n"
        "Section: web\n"
        "Priority: optional\n"
        f"Architecture: {ARCH}\n"
        f"Maintainer: {MAINTAINER}\n"
        f"Homepage: {REPO}\n"
        f"Installed-Size: {installed_size}\n"
        "Depends: ca-certificates\n"
        "Recommends: xdg-utils\n"
        "Description: local tag-first booru for books\n"
        " Bookbooru keeps tags, aliases, implications and global tags as the\n"
        " organizing model for a self-hosted EPUB, FB2, PDF and HTML library.\n"
        " It includes in-browser readers, read-aloud and PDF OCR support, and\n"
        " downloaders for AO3 and RanobeLIB.\n"
        " .\n"
        " The web UI is embedded in a single binary; each library is one SQLite\n"
        " database and books remain ordinary files in ordinary folders.\n"
    ).encode("utf-8")

    control_files = {
        "control": (control, 0o644),
        "md5sums": (md5sums.encode("utf-8"), 0o644),
    }
    debian_binary = b"2.0\n"
    deb = (
        b"!<arch>\n"
        + ar_member("debian-binary", debian_binary)
        + ar_member("control.tar.xz", tar_bytes(control_files))
        + ar_member("data.tar.xz", tar_bytes(files))
    )
    out_path = ROOT / "dist" / f"v{VERSION}" / f"{APP}-v{VERSION}-linux-{ARCH}.deb"
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_bytes(deb)
    print(out_path)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
