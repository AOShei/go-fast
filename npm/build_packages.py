#!/usr/bin/env python3
"""Build the go-fast-docs npm packages from the gofast archives of a release.

The package go-fast-docs holds the JavaScript; one package per platform,
@go-fast-docs/<os>-<cpu>, holds that platform's gofast binary, and npm
installs only the one that fits (its "os" and "cpu"), as an optional
dependency of go-fast-docs at the same version. The platforms' packages
are in the go-fast-docs organisation's scope, as esbuild's are in its
own: only the organisation can publish there.

    python3 npm/build_packages.py --dist dist --archive-version 0.7.3 --version 0.7.3 --out npm-out

writes a directory for each package under --out, ready for `npm pack` or
`npm publish`: go-fast-docs, and go-fast-docs-<os>-<cpu> for a platform's,
the name `npm pack` gives its file. The standard library only.
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import shutil
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
MAIN = HERE / "go-fast-docs"
NAME = "go-fast-docs"
SCOPE = "@go-fast-docs"

# The archives' binaries are the wheels' too: read them the same way.
_spec = importlib.util.spec_from_file_location("build_wheels", ROOT / "python" / "build_wheels.py")
assert _spec and _spec.loader
_wheels = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(_wheels)

# Go's names, and Node's (process.platform, process.arch).
TARGETS = [
    ("linux", "amd64", "linux", "x64"), ("linux", "arm64", "linux", "arm64"),
    ("darwin", "amd64", "darwin", "x64"), ("darwin", "arm64", "darwin", "arm64"),
    ("windows", "amd64", "win32", "x64"), ("windows", "arm64", "win32", "arm64"),
]
MAIN_FILES = ["index.js", "index.d.ts", "bin/gofast.js", "README.md"]


def write_json(path: Path, value: dict) -> None:
    path.write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def platform_package(dist: Path, archive_version: str, version: str, goos: str, goarch: str,
                     os_: str, cpu: str, main: dict, out: Path) -> tuple[str, Path]:
    name = f"{SCOPE}/{os_}-{cpu}"
    d = out / f"{NAME}-{os_}-{cpu}"
    (d / "bin").mkdir(parents=True)
    exe = "gofast.exe" if goos == "windows" else "gofast"
    binary = d / "bin" / exe
    binary.write_bytes(_wheels.binary_of(dist, archive_version, goos, goarch))
    binary.chmod(0o755)
    for f in ("LICENSE", "NOTICE"):
        shutil.copyfile(ROOT / f, d / f)
    where = {"linux": "Linux", "darwin": "macOS", "win32": "Windows"}[os_]
    (d / "README.md").write_text(
        f"# {name}\n\nThe `gofast` command for {where} on {cpu}, installed by "
        f"[{NAME}](https://www.npmjs.com/package/{NAME}) on that platform. Install {NAME}, not this.\n",
        encoding="utf-8")
    write_json(d / "package.json", {
        "name": name,
        "version": version,
        "description": f"The gofast command for {where} on {cpu}, for {NAME}",
        "homepage": main["homepage"],
        "repository": {**main["repository"], "directory": "npm"},
        "license": main["license"],
        "author": main["author"],
        "os": [os_],
        "cpu": [cpu],
        "files": [f"bin/{exe}", "LICENSE", "NOTICE"],
        "preferUnplugged": True,
    })
    return name, d


def build(dist: Path, archive_version: str, version: str, out: Path) -> list[Path]:
    if out.exists():
        raise SystemExit(f"{out} exists; give a new directory")
    main = json.loads((MAIN / "package.json").read_text(encoding="utf-8"))
    platforms = [platform_package(dist, archive_version, version, *t, main, out) for t in TARGETS]
    d = out / NAME
    for f in MAIN_FILES:
        (d / f).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(MAIN / f, d / f)
    (d / "bin" / "gofast.js").chmod(0o755)
    for f in ("LICENSE", "NOTICE"):
        shutil.copyfile(ROOT / f, d / f)
    main["version"] = version
    main["files"] = MAIN_FILES + ["LICENSE", "NOTICE"]
    main["optionalDependencies"] = {n: version for n, _ in platforms}
    write_json(d / "package.json", main)
    return [pd for _, pd in platforms] + [d]


def main() -> int:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--dist", type=Path, required=True, help="the directory of the release's archives")
    p.add_argument("--archive-version", required=True, help="the version in the archives' names")
    p.add_argument("--version", required=True, help="the packages' version")
    p.add_argument("--out", type=Path, required=True, help="a new directory for the packages")
    a = p.parse_args()
    for d in build(a.dist, a.archive_version, a.version, a.out):
        print(d)
    return 0


if __name__ == "__main__":
    sys.exit(main())
