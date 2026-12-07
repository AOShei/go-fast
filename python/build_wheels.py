#!/usr/bin/env python3
"""Build the go-fast-docs wheels from the gofast archives of a release.

    python python/build_wheels.py --dist dist --archive-version 0.7.2 --version 0.7.2 --out dist/wheels

One wheel per platform: this package's Python and the gofast binary of
the archive for that platform. The binary needs nothing of the system (it
is pure Go), so a Linux wheel is for glibc and musl alike; a macOS
wheel's tag says the oldest macOS the binary itself declares. The wheels
are the same bytes for the same inputs. Standard library only.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import io
import os
import struct
import sys
import tarfile
import tomllib
import zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
PACKAGE = HERE / "src" / "gofast"
TARGETS = [("linux", "amd64"), ("linux", "arm64"), ("darwin", "amd64"), ("darwin", "arm64"),
           ("windows", "amd64"), ("windows", "arm64")]
# Zip entries are dated so, unless SOURCE_DATE_EPOCH says otherwise: a
# wheel's bytes do not depend on when it was built.
DATE = (1980, 1, 1, 0, 0, 0)


def macos_min(binary: bytes) -> tuple[int, int]:
    """The oldest macOS a Mach-O binary declares it runs on."""
    if binary[:4] != b"\xcf\xfa\xed\xfe":
        raise ValueError("not a 64-bit little-endian Mach-O file")
    ncmds = struct.unpack_from("<I", binary, 16)[0]
    off = 32
    for _ in range(ncmds):
        cmd, size = struct.unpack_from("<II", binary, off)
        if cmd == 0x32:  # LC_BUILD_VERSION: platform, minos, ...
            v = struct.unpack_from("<I", binary, off + 12)[0]
            return v >> 16, (v >> 8) & 0xFF
        if cmd == 0x24:  # LC_VERSION_MIN_MACOSX: version, sdk
            v = struct.unpack_from("<I", binary, off + 8)[0]
            return v >> 16, (v >> 8) & 0xFF
        off += size
    raise ValueError("no minimum macOS version in the binary")


def platform_tags(goos: str, goarch: str, binary: bytes) -> list[str]:
    if goos == "linux":
        m = {"amd64": "x86_64", "arm64": "aarch64"}[goarch]
        return [f"manylinux_2_17_{m}", f"manylinux2014_{m}", f"musllinux_1_1_{m}"]
    if goos == "darwin":
        major, minor = macos_min(binary)
        return [f"macosx_{major}_{minor}_{ {'amd64': 'x86_64', 'arm64': 'arm64'}[goarch] }"]
    return [{"amd64": "win_amd64", "arm64": "win_arm64"}[goarch]]


def binary_of(dist: Path, archive_version: str, goos: str, goarch: str) -> bytes:
    stem = dist / f"gofast_{archive_version}_{goos}_{goarch}"
    if goos == "windows":
        with zipfile.ZipFile(f"{stem}.zip") as z:
            return z.read("gofast.exe")
    with tarfile.open(f"{stem}.tar.gz") as t:
        f = t.extractfile("gofast")
        if f is None:
            raise ValueError(f"{stem}.tar.gz: no gofast file")
        return f.read()


def metadata(version: str) -> str:
    p = tomllib.loads((HERE / "pyproject.toml").read_text())["project"]
    lines = [
        "Metadata-Version: 2.4",
        f"Name: {p['name']}",
        f"Version: {version}",
        f"Summary: {p['description']}",
        f"Author: {p['authors'][0]['name']}",
        f"License-Expression: {p['license']}",
        "License-File: LICENSE",
        "License-File: NOTICE",
        f"Keywords: {','.join(p['keywords'])}",
        *(f"Classifier: {c}" for c in p["classifiers"]),
        *(f"Project-URL: {k}, {v}" for k, v in p["urls"].items()),
        f"Requires-Python: {p['requires-python']}",
        "Description-Content-Type: text/markdown",
    ]
    return "\n".join(lines) + "\n\n" + (HERE / p["readme"]).read_text()


def record_line(name: str, data: bytes) -> str:
    digest = base64.urlsafe_b64encode(hashlib.sha256(data).digest()).rstrip(b"=").decode()
    return f"{name},sha256={digest},{len(data)}"


def build(version: str, goos: str, goarch: str, binary: bytes, out: Path) -> Path:
    tags = platform_tags(goos, goarch, binary)
    info = f"go_fast_docs-{version}.dist-info"
    init = (PACKAGE / "__init__.py").read_text()
    marker = '__version__ = "0.0.0.dev0"'
    if init.count(marker) != 1:
        raise ValueError(f"__init__.py has no {marker}")
    files: list[tuple[str, bytes, int]] = [
        ("gofast/__init__.py", init.replace(marker, f'__version__ = "{version}"').encode(), 0o644),
        ("gofast/__main__.py", (PACKAGE / "__main__.py").read_bytes(), 0o644),
        ("gofast/_binary.py", (PACKAGE / "_binary.py").read_bytes(), 0o644),
        ("gofast/py.typed", b"", 0o644),
        (f"gofast/bin/gofast{'.exe' if goos == 'windows' else ''}", binary, 0o755),
        (f"{info}/METADATA", metadata(version).encode(), 0o644),
        (f"{info}/WHEEL", ("Wheel-Version: 1.0\nGenerator: go-fast-docs build_wheels.py\nRoot-Is-Purelib: false\n"
                           + "".join(f"Tag: py3-none-{t}\n" for t in tags)).encode(), 0o644),
        (f"{info}/entry_points.txt", b"[console_scripts]\ngofast = gofast.__main__:main\n", 0o644),
        (f"{info}/licenses/LICENSE", (ROOT / "LICENSE").read_bytes(), 0o644),
        (f"{info}/licenses/NOTICE", (ROOT / "NOTICE").read_bytes(), 0o644),
    ]
    record = "".join(record_line(n, d) + "\n" for n, d, _ in files) + f"{info}/RECORD,,\n"
    files.append((f"{info}/RECORD", record.encode(), 0o644))
    date = DATE
    if "SOURCE_DATE_EPOCH" in os.environ:
        import time
        date = time.gmtime(int(os.environ["SOURCE_DATE_EPOCH"]))[:6]
    path = out / f"go_fast_docs-{version}-py3-none-{'.'.join(tags)}.whl"
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as z:
        for name, data, mode in files:
            zi = zipfile.ZipInfo(name, date)
            zi.external_attr = (0o100000 | mode) << 16
            zi.compress_type = zipfile.ZIP_DEFLATED
            z.writestr(zi, data)
    path.write_bytes(buf.getvalue())
    return path


def main() -> int:
    a = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    a.add_argument("--dist", type=Path, required=True, help="GoReleaser's dist directory")
    a.add_argument("--archive-version", required=True, help="the version in the archives' names")
    a.add_argument("--version", required=True, help="the wheels' version (PEP 440)")
    a.add_argument("--out", type=Path, required=True)
    args = a.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    for goos, goarch in TARGETS:
        print(build(args.version, goos, goarch, binary_of(args.dist, args.archive_version, goos, goarch), args.out).name)
    return 0


if __name__ == "__main__":
    sys.exit(main())
