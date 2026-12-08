# go-fast-docs

Read documents of many formats into one model of text and tables, each block traced to its source: PDF, XPS; Word, Excel, PowerPoint and Visio (2007 and later, and 97-2003); OpenDocument; RTF; email (`.eml`, `.mbox`, Outlook `.msg`), calendars and contacts; HTML, Markdown, plain text, EPUB, CSV, Jupyter notebooks, JSON and YAML; XML of any schema; and the files in zip, tar and gzip archives.

```
npm install go-fast-docs
```

```js
const gofast = require('go-fast-docs');   // or: import * as gofast from 'go-fast-docs'

const doc = await gofast.extract('report.pdf');                  // the model, as an object
const md = await gofast.extract('notes.docx', { format: 'markdown' });

for await (const r of gofast.extractMany(['inbox/', 'archive.zip'], { workers: 8 })) {
  if (r.ok) index(r.path, r.document);
  else console.log(r.path, r.error ?? r.skipped);
}
```

The package runs the `gofast` command, a single program with no dependencies, which npm installs with it from the package for your platform (`@go-fast-docs/linux-x64`, `linux-arm64`, `darwin-x64`, `darwin-arm64`, `win32-x64`, `win32-arm64`). Installing it also gives the command: `npx gofast -h`. Node 22 or later; macOS 13 or later.

**The model** is go-fast-core's, given as JSON: a document has parts (pages, sheets, slides, a body), parts have blocks (headings, paragraphs, list items, tables, images, notes), and every block is traced to its source (`loc`: a box on a page, a cell range, byte offsets, an anchor), so an answer built from it can be cited. Its fields are described in [go-fast-core](https://github.com/go-fast-docs/go-fast-core). `format: 'markdown'` and `'text'` give the document as a string.

**Errors** are `ExtractError`s named by their kind (`error.kind`), each with a class: `NotFoundError`, `MalformedError`, `UnsupportedError`, `PasswordRequiredError`, `WrongPasswordError`, `KeyRequiredError`, `LimitExceededError`. `extractMany` does not throw for one file: its result has the `error`, and reading goes on.

**Options** are the command's flags in camel case: `spans: true` (styling and links within the text), `cells: true` (spreadsheet cells with their types and formulas), `images: 'none' | 'meta' | 'data'`, `locMarkers: true` (places in Markdown and text, for chunking), the limits (`maxTextBytes`, ...), and others: see `gofast -h` and `index.d.ts`. `password` opens an encrypted file; it reaches the command through its environment, not its command line, where other users of the machine could read it.

The source, the command's documentation and the changelog are at [go-fast-docs/go-fast](https://github.com/go-fast-docs/go-fast). The package's version is the version of the command it runs.
