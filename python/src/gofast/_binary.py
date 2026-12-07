"""Where the gofast command this package runs is."""

from __future__ import annotations

import os
import sys
from pathlib import Path

_NAME = "gofast.exe" if sys.platform == "win32" else "gofast"


def binary_path() -> str:
    """The path of the gofast command this package runs.

    The command installed with the package, in ``gofast/bin``; or the one
    the environment variable ``GOFAST_BINARY`` names, which takes
    precedence (for a build of your own).
    """
    env = os.environ.get("GOFAST_BINARY")
    if env:
        return env
    path = Path(__file__).resolve().parent / "bin" / _NAME
    if not path.is_file():
        raise FileNotFoundError(
            f"no gofast command at {path}: this installation of go-fast-docs has none for this "
            "platform; install a wheel for it, or set GOFAST_BINARY to a gofast command"
        )
    return str(path)
