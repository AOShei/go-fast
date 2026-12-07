"""The gofast command, as installed with the package: ``gofast`` or
``python -m gofast`` runs it with the arguments given."""

from __future__ import annotations

import os
import subprocess
import sys

from ._binary import binary_path


def main() -> None:
    path = binary_path()
    args = [path, *sys.argv[1:]]
    if sys.platform == "win32":
        # Windows has no exec: run it and pass its status on.
        sys.exit(subprocess.call(args))
    os.execv(path, args)


if __name__ == "__main__":
    main()
