# go-fast-docs: go-fast for Python

Read documents of many formats into one model of text and tables, each block traced to its source: PDF, XPS; Word, Excel, PowerPoint and Visio (2007 and later, and 97-2003); OpenDocument; RTF; email (`.eml`, `.mbox`, Outlook `.msg`), calendars and contacts; HTML, Markdown, plain text, EPUB, CSV, Jupyter notebooks, JSON and YAML; XML of any schema; and the files in zip, tar and gzip archives.

```
pip install go-fast-docs
```

```python
import gofast

doc = gofast.extract("report.pdf")                 # the document, as a dict
md = gofast.extract("notes.docx", format="markdown")

for r in gofast.extract_many(["inbox/", "archive.zip"], workers=8):
    if r.ok:
        index(r.path, r.document)
    else:
        print(r.path, r.error or r.skipped)
```

The package is `go-fast-docs` on PyPI, as `go-fast` was too close to another project's name; its module is `gofast`. It carries the `gofast` command, a single program with no dependencies, for Linux, macOS and Windows on x86-64 and arm64; each call runs it. Installing the package also installs the command: `gofast -h`.

**The model** is go-fast-core's, given as JSON: a document has parts (pages, sheets, slides, a body), parts have blocks (headings, paragraphs, list items, tables, images, notes), and every block is traced to its source (`loc`: a box on a page, a cell range, byte offsets, an anchor), so an answer built from it can be cited. Its fields are described in [go-fast-core](https://github.com/go-fast-docs/go-fast-core). `format="markdown"` and `"text"` give the document as a string.

**Errors** are exceptions named by their kind, all `gofast.ExtractError`: `NotFound` (also a `FileNotFoundError`), `Malformed`, `Unsupported`, `PasswordRequired`, `WrongPassword`, `KeyRequired`, `LimitExceeded`. `extract_many` does not raise for one file: its `Result` has the `error`, and reading goes on.

**Options** are the command's flags by name: `spans=True` (styling and links within the text), `cells=True` (spreadsheet cells with their types and formulas), `images="none"`, `"meta"` or `"data"`, `loc_markers=True` (places in Markdown and text, for chunking), the limits (`max_text_bytes=...`), and others: see `gofast -h`. `password=` opens an encrypted file; it reaches the command through its environment, not its command line, where other users of the machine could read it.

The source, the command's documentation and the changelog are at [go-fast-docs/go-fast](https://github.com/go-fast-docs/go-fast). The package's version is the version of the command it carries.
