"""Tests of the package against a real gofast command: the one installed
with it, or the one GOFAST_BINARY names."""

from __future__ import annotations

import io
import os
import subprocess
import sys
import zipfile
from pathlib import Path

import pytest

import gofast

HERE = Path(__file__).resolve().parent
# The command's test workbook, encrypted with the password "s3cret".
ENCRYPTED = HERE.parent.parent / "cmd" / "gofast" / "testdata" / "encrypted.xlsx"


def test_extract_json(tmp_path: Path) -> None:
    p = tmp_path / "a.md"
    p.write_text("# Title\n\nSome **bold** text.\n")
    doc = gofast.extract(p)
    assert doc["source"]["format"] == "md"
    blocks = doc["parts"][0]["blocks"]
    assert [b["kind"] for b in blocks] == ["heading", "paragraph"]
    assert blocks[1]["text"] == "Some bold text."
    assert "spans" not in blocks[1]
    assert "spans" in gofast.extract(p, spans=True)["parts"][0]["blocks"][1]


def test_extract_markdown_and_text(tmp_path: Path) -> None:
    p = tmp_path / "a.html"
    p.write_text("<h1>Title</h1><p>Para.</p>")
    assert gofast.extract(p, format="markdown") == "# Title\n\nPara.\n"
    assert "Para." in gofast.extract(p, format="text")


def test_extract_bytes() -> None:
    doc = gofast.extract_bytes(b"<p>From bytes.</p>")
    assert doc["source"]["name"] == "-"
    assert doc["parts"][0]["blocks"][0]["text"] == "From bytes."


def test_errors(tmp_path: Path) -> None:
    with pytest.raises(gofast.NotFound) as e:
        gofast.extract(tmp_path / "missing.pdf")
    assert isinstance(e.value, FileNotFoundError)
    bad = tmp_path / "bad.pdf"
    bad.write_bytes(b"%PDF-1.4 garbage")
    with pytest.raises(gofast.Malformed) as e:
        gofast.extract(bad)
    assert e.value.kind == "malformed" and e.value.path == str(bad) and e.value.message
    with pytest.raises(TypeError):
        gofast.extract(bad, no_such_option=True)
    with pytest.raises(ValueError):
        gofast.extract(bad, format="xml")


def test_password() -> None:
    with pytest.raises(gofast.PasswordRequired):
        gofast.extract(ENCRYPTED)
    with pytest.raises(gofast.WrongPassword):
        gofast.extract(ENCRYPTED, password="wrong")
    doc = gofast.extract(ENCRYPTED, password="s3cret")
    assert doc["source"]["format"] == "xlsx"


def test_password_not_on_command_line() -> None:
    args, env = gofast._command("json", 1, "s3cret", {})
    assert "s3cret" not in args
    assert env is not None and env[gofast._PASSWORD_ENV] == "s3cret"


def test_extract_many(tmp_path: Path) -> None:
    (tmp_path / "d").mkdir()
    (tmp_path / "d" / "one.txt").write_text("One.\n")
    (tmp_path / "d" / "two.txt").write_text("Two.\n")
    z = tmp_path / "a.zip"
    with zipfile.ZipFile(z, "w") as f:
        f.writestr("in.txt", "In the zip.\n")
    bad = tmp_path / "bad.pdf"
    bad.write_bytes(b"%PDF-1.4 garbage")
    paths = [tmp_path / "d", bad, tmp_path / "missing.txt", z]
    results = list(gofast.extract_many(paths, workers=2))
    assert [r.path for r in results] == [
        str(tmp_path / "d" / "one.txt"), str(tmp_path / "d" / "two.txt"), str(bad),
        str(tmp_path / "missing.txt"), str(z) + "/in.txt",
    ]
    assert [r.ok for r in results] == [True, True, False, False, True]
    assert isinstance(results[2].error, gofast.Malformed)
    assert isinstance(results[3].error, gofast.NotFound)
    assert results[4].document["parts"][0]["blocks"][0]["text"] == "In the zip."
    md = list(gofast.extract_many([tmp_path / "d"], format="markdown"))
    assert [r.document for r in md] == ["One.\n", "Two.\n"]
    assert list(gofast.extract_many([])) == []


def test_extract_many_stops_early(tmp_path: Path) -> None:
    for i in range(50):
        (tmp_path / f"{i:02}.txt").write_text(f"File {i}.\n")
    it = gofast.extract_many([tmp_path], workers=1)
    first = next(it)
    assert first.ok and first.path.endswith("00.txt")
    it.close()  # stops the command


def test_several_documents_refused(tmp_path: Path) -> None:
    (tmp_path / "a.txt").write_text("A.\n")
    (tmp_path / "b.txt").write_text("B.\n")
    with pytest.raises(ValueError, match="extract_many"):
        gofast.extract(tmp_path)


def test_version_and_command() -> None:
    v = gofast.version()
    assert v.startswith("v") or v.startswith("(devel)")
    out = subprocess.run([sys.executable, "-m", "gofast", "-version"], capture_output=True, text=True, check=True).stdout
    assert out.strip() == "gofast " + v
