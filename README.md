# go-fast

The front door of the go-fast libraries. It reads a file of any of their formats by sending it to the library that reads it, opens zip, tar and gzip archives, and reads many files in parallel. Everything comes out in the shared document model, `gofastcore.Document` (`github.com/go-fast-docs/go-fast-core`).

**Status: v0.9.0 (2026-12-10), on go-fast-core v0.6.4 (schema 0.4).** It pins go-fast-pdf v0.13.0, go-fast-ooxml v0.15.0, go-fast-msbin v0.13.0, go-fast-odf v0.12.0, go-fast-rtf v0.12.0, go-fast-html v0.16.0, go-fast-email v0.12.0 and go-fast-xml v0.17.0. The changes are in [`CHANGELOG.md`](CHANGELOG.md). Changes not yet released are in [`changelog.d`](changelog.d), one file for each.

```
gofast -dir out/ ~/documents/            # one JSON file per document, in a tree like the input's
gofast reports.zip > reports.jsonl       # each file in the archive is one JSON line
gofast -format markdown notes.docx       # one document as Markdown
```

## Install

**Binaries**, from v0.7.0: the [releases page](https://github.com/go-fast-docs/go-fast/releases) has `gofast` for Linux, macOS and Windows, on amd64 (x86-64) and arm64, as `.tar.gz` (`.zip` for Windows), with LICENSE, NOTICE, README.md and CHANGELOG.md. Unpack it and put `gofast` on your `PATH`. Each release lists the SHA-256 of every archive, and GitHub holds a build-provenance attestation for each, which says it was built from the tagged source by this repository's release workflow. From v0.8.0:

```
gh attestation verify gofast_0.8.0_linux_amd64.tar.gz -R go-fast-docs/go-fast
```

v0.7.0 to v0.7.4 were built before the repository moved to the go-fast-docs organisation; their attestations are held under its former owner:

```
gh attestation verify gofast_0.7.4_linux_amd64.tar.gz --owner AOShei
```

**Homebrew**, on macOS, from v0.7.1:

```
brew install AOShei/tap/gofast
```

The macOS binaries are not signed by Apple yet. The Homebrew cask removes the mark macOS puts on what is downloaded; a binary downloaded with a browser keeps it, and macOS will not run it until it is removed: `xattr -d com.apple.quarantine gofast`.

**Linux packages**, from v0.8.1: each release has a `.deb` and an `.rpm` for amd64 and arm64, which install `gofast` in `/usr/bin`:

```
sudo apt install ./gofast_0.8.1_amd64.deb        # Debian, Ubuntu
sudo dnf install ./gofast-0.8.1-1.x86_64.rpm     # Fedora, RHEL
```

They are not in a package repository: a new version is installed the same way.

**Scoop**, on Windows, from v0.8.1:

```
scoop bucket add aoshei https://github.com/AOShei/scoop-bucket
scoop install aoshei/gofast
```

**Python**, from v0.7.2, on Linux, macOS (13 or later) and Windows, x86-64 and arm64, Python 3.10 or later:

```
pip install go-fast-docs
```

```python
import gofast

doc = gofast.extract("report.pdf")                 # the JSON model, as a dict
md = gofast.extract("notes.docx", format="markdown")
for r in gofast.extract_many(["inbox/", "archive.zip"]):
    print(r.path, r.document if r.ok else r.error)
```

The package carries the `gofast` binary of its version and runs it; installing it also installs the command. Its documentation is [python/README.md](python/README.md).

**Node.js**, on the same platforms, Node 22 or later, from v0.8.2:

```
npm install go-fast-docs
```

```js
import { extract, extractMany } from 'go-fast-docs';

const doc = await extract('report.pdf');            // the JSON model, as an object
for await (const r of extractMany(['inbox/', 'archive.zip'])) {
  console.log(r.path, r.ok ? r.document : r.error);
}
```

As the Python package does, it runs the `gofast` binary of its version, which npm installs with it from the package for the platform (`@go-fast-docs/linux-x64`, ...); `npx gofast` is the command. Its documentation is [npm/go-fast-docs/README.md](npm/go-fast-docs/README.md).

**With Go** 1.26 or later:

```
go install github.com/go-fast-docs/go-fast/cmd/gofast@latest
```

## What is read, and by which library

| Formats | Library |
|---|---|
| PDF; XPS and OpenXPS (`.xps`, `.oxps`) | [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf) |
| Word, Excel and PowerPoint 2007 and later (`.docx`, `.xlsx`, `.xlsb`, `.pptx` and their macro and template variants); Visio 2013 and later: drawings, templates and stencils, with and without macros (`.vsdx`, `.vsdm`, `.vstx`, `.vstm`, `.vssx`, `.vssm`; the binary `.vsd` and the XML `.vdx` of Visio 2003-2010 are not read as Visio); and Office documents saved as one XML file: Flat OPC, Word 2003's XML document and Excel 2003's XML spreadsheet | [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml) |
| Word, Excel and PowerPoint 97-2003, Word 6/95 and Excel 5/95 (`.doc`, `.xls`, `.ppt` and their templates and shows) | [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin) |
| OpenDocument text, spreadsheets, presentations and drawings (`.odg`), their templates, master documents (`.odm`, `.otm`) and HTML templates (`.oth`), and their flat XML forms | [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf) |
| RTF | [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf) |
| Email: `.eml`, `.mbox`, Outlook `.msg`, TNEF (`winmail.dat`); calendars (`.ics`, `.ifb`, `.vcs`) and contact lists (`.vcf`, `.vcard`) | [go-fast-email](https://github.com/go-fast-docs/go-fast-email) |
| HTML, Markdown (also Cursor rules `.mdc`, Quarto `.qmd`, R Markdown `.Rmd`; front matter to the metadata), plain text, EPUB, CSV, TSV, Jupyter notebooks, JSON and YAML (`.json`, `.jsonc`, `.jsonl`, `.ndjson`, `.jsonlines`, `.geojson`, `.yaml`, `.yml`; cut along their structure, records as tables; by name, never by content), web pages saved as one file (`.mht`, `.mhtml`), subtitles (`.srt`, `.vtt`, `.webvtt`) | [go-fast-html](https://github.com/go-fast-docs/go-fast-html) |
| XML of any schema (`.xml`, `.dita`, `.ditamap`, `.docbook`, `.tei`, `.rss`, `.atom`, and the translation files `.xlf`, `.xliff`, `.tmx`, `.sdlxliff`, `.mxliff`, `.mqxliff`), with 26 built-in profiles: Akoma Ntoso, BOAMP, Canadian federal laws, HL7 CDA, Cross Industry Invoice (Factur-X, ZUGFeRD 2, XRechnung), CLML, DILA case law, DITA, DocBook, EU eForms, web feeds (RSS, Atom), Formex, JATS, Légifrance, NewsML-G2, NITF, patents, PubMed, S1000D, Service-Public, TED, TEI, TMX, UBL invoices (Peppol) and XLIFF 1.x and 2.x. A feed is one document. The `feed` profile hands an item's HTML, `newsml-g2` an item's XHTML body, `boamp` a notice's HTML page, and the invoice and XLIFF profiles their base64 attachments, to the library that reads them, as child documents | [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml) |
| zip, tar, gzip (`.tar.gz`, `.tgz`, `.gz`) | this module |

**How the format is decided** (`Detect`):
1. A declared media type, for an embedded document (an attachment's `Content-Type`). The types mail programs give files they don't know better (`application/octet-stream`, `application/zip`, `text/plain`) yield to a known extension: a `.docx` sent as `application/zip` is still Word. A file declared `text/plain` with no such extension is text. `application/xml`, `text/xml` and any other `+xml` type are XML, but for `application/xhtml+xml` and `image/svg+xml`, which go-fast-html reads (XHTML, and `.xhtml` files, as XHTML: a self-closing tag such as `<title/>` closes its element).
2. The extension of the name.
3. The bytes:
   - `%PDF-1.` or `%PDF-2.` in the first 1 KiB is PDF.
   - A zip archive is XPS or OpenXPS, go-fast-pdf's, if its package relationships (`_rels/.rels`) lead to a fixed document sequence (type `…/fixedrepresentation`, in the XPS or the OpenXPS namespace), as go-fast-pdf tells them; an XPS document has `[Content_Types].xml` as an Office file has. Otherwise it is Office if it has `[Content_Types].xml`, or if its package relationships (`_rels/.rels`) name a Visio document (some programs write Visio drawings without `[Content_Types].xml`); OpenDocument or EPUB if its `mimetype` member says so; and otherwise an archive.
   - gzip and tar are archives.
   - `{\rtf` is RTF.
   - An OLE compound file is Word, Excel or PowerPoint 97-2003 (go-fast-msbin) when its directory holds those formats' streams (go-fast-msbin's `Detect`), and otherwise email. An encrypted XPS document is a compound file too; its `.xps` or `.oxps` name sends it to go-fast-pdf (step 2), which says what it is and refuses it.
   - A web page a browser saved as one file (MHTML: a `Snapshot-Content-Location` header, or `From` "Saved by ...", and a `multipart/related` content type, as go-fast-html's `Detect` tells it) is go-fast-html's, before the test for a message.
   - A calendar or a contact list (a first line `BEGIN:VCALENDAR`, `BEGIN:VCARD`, or `BEGIN:` and a component a calendar holds) is email.
   - A TNEF stream, a mailbox's `From ` line (an address, then a date with a time) or a message's header lines (at least two of the headers messages have, one of them `From`, `Received`, `Return-Path`, `Message-ID`, `MIME-Version` or `Delivered-To`) are email.
   - An OpenDocument flat XML file is OpenDocument.
   - XML is go-fast-xml's: input that begins with an XML declaration (`<?xml`), that has a document type declaration naming a root element other than `html` or `svg`, or whose first element declares a namespace. A first element named `html` or `svg`, or in the XHTML or SVG namespace, stays with go-fast-html. XML with none of these marks (no declaration, no document type, no namespace) is read as HTML, unless its name or media type says XML.
   - Binary input (images, audio, executables) is read by none.
   - Anything else is what go-fast-html makes of it: HTML when it is markup, else plain text.

**Office documents saved as XML** go to go-fast-ooxml, whichever of the steps above sent them to go-fast-xml (a `.xml` name, an XML media type, or the bytes). They are known by the root element and its namespace, within the first 64 KiB, as go-fast-ooxml knows them: Flat OPC's `pkg:package` (read as `docx`, `xlsx` or `pptx`, with `extra.packaging` `flat_opc`), Word 2003's `w:wordDocument` (format `wordml`) and Excel 2003's `Workbook` (format `spreadsheetml`). The root is found as go-fast-ooxml finds it, with go-fast-core's XML scanner: past processing instructions, comments and document type declarations, with an internal subset or without, one or more (go-fast-ooxml reads nothing a declaration declares: a reference to an entity its internal subset declares is kept as written, and the document says so with `input.repaired`), in UTF-8, UTF-16 and the single- and double-byte sets Office writes (the Windows code pages, ISO 8859, Shift_JIS, GBK, EUC-KR, Big5). The media types `application/vnd.ms-wordml` and `application/vnd.ms-spreadsheetml` go to go-fast-ooxml too.

**Office 97-2003 files** are decided by their bytes even when their name (`.doc`, `.dot`, `.xls`, `.xlt`, `.xla`, `.ppt`, `.pps`, `.pot`) or media type (`application/msword`, `application/vnd.ms-excel`, `application/vnd.ms-powerpoint`) says what they are. A compound file goes to go-fast-msbin when its directory holds a Word, Excel or PowerPoint file. Other bytes go where they say: RTF, HTML or XML saved as `.doc` or `.xls`, a zip named `.xls`. Bytes no library reads (an Excel 2 to 4 workbook, a Word 2 document) go to go-fast-msbin, which says what the file is. An Outlook message named `.doc` is still a message. A compound file named as Office that go-fast-msbin's `Detect` does not name (its directory is damaged) and go-fast-email does not read gets go-fast-msbin's error.

**Text that declares no character set** and is not UTF-8 is read in the set its bytes are certainly in (Shift_JIS, GBK, Big5, EUC-KR, windows-1251, windows-1252, UTF-16 without a byte order mark), with the warning `text.encoding_detected`, by go-fast-html and go-fast-email; go-fast-xml also recognises an encoding from the bytes, with the same warning. Where no set is certain, a text file is refused (`gofasthtml.ErrEncodingUnknown`, which wraps `ErrUnsupported`), XML is refused (`ErrUnsupported`) and a message's text keeps U+FFFD; `-charset` (`Extractor.Charset`) gives the set to use then. It never overrides a set the input declares: a `<meta>`, an XML declaration's `encoding` or a `charset` parameter wins.

**Embedded documents** are read by whichever library reads their format. A PDF attached to a message, a workbook embedded in a presentation, and a zip attached to a message (whose members become the zip's children) all come with the document that holds them. Core's depth limit (`-max-depth`, default 4) bounds how deeply they nest.

## Archives

The command reads **each file of an archive as a document of its own**. Its `Source.Name` is the archive's name and the path inside it: `data.zip/reports/q3.pdf`. Archives inside archives are opened too, down to `-max-depth`.

A file read from an archive gives the same document as the file read on its own, except for its name. Over 449 files of every format, packed as zip (stored and deflated), tar and tar.gz, the documents were identical.

**Members that are not read** are reported on standard error with the reason, and the exit status is then 1:
- an encrypted zip member;
- a sparse tar member (its bytes in the archive are not its content);
- a zip member said to be larger than its compressed bytes allow (deflate makes at most 1,032 bytes of one);
- a compression method Go does not decode (only stored and deflated are read);
- a name that is not a path inside the archive (an element `..`);
- a member past one of the bounds below;
- an archive nested past `-max-depth`.

A tar hard link to a member before it is another name for that member, read under its own name: it is noted on standard error, not counted as a failure. A hard link to a file not in the archive is a member not read. Directories, symbolic links and devices are skipped silently.

A member's name is cleaned: no leading `/` or drive letter, and no `.` element or control character.

**Bounds**, against archives built to exhaust memory or time:

| Bound | Flag | Default |
|---|---|---|
| One member, decompressed (held in memory to be read; a member stored uncompressed in a zip or plain tar is read in place) | `-max-member-bytes` | 1 GiB |
| Everything decompressed from one archive and the archives in it | `-max-archive-bytes` | 64 GiB |
| Decompressed members held in memory at once by all the workers | `-max-memory-bytes` | 4 GiB (a larger member is still read, alone; an archive inside an archive stays held until its members are read; so does a `.gz` or `.tar.gz` file, below) |
| Members of an archive read as one document (`Extractor.Extract`, or an archive embedded in a document) | `Extractor.MaxArchiveMembers` | 10,000 |

A `.gz` or `.tar.gz` file of up to 1 GiB is read into memory and held while it is walked, counted under `-max-memory-bytes`: go-fast-core's `inflate` decompresses it about twice as fast as `compress/gzip`, which reads a larger file a piece at a time. The 1 GiB trades memory for speed: a 187 MB `.tar.gz` of 2,457 ODT files is walked in 0.46 s instead of 1.0 s, with a peak of 430 MB instead of 72 MB (the file, and the garbage collector's headroom over it). Zip members are decompressed with `inflate` too, a piece at a time, whatever their size.

A zip cut short, which has lost the directory at its end, is read by its members' own headers (go-fast-core's `ziprecover`, as every go-fast library reads one). The members found are read; the one the file ends inside is reported as not read, and the archive is then reported damaged, saying how many members were found. Finding where members end is bounded by `-max-archive-bytes`.

A zip whose members overlap is refused: no real archive shares bytes between members, and it is how the zip bombs that reach petabytes are built.

As one document (`Extractor.Extract`, or embedded in a document), an archive has format `zip`, `tar` or `gzip`. It has one empty `body` part, with `part.no_text` at info, and its members are its children.

## The command

```
gofast [flags] file-or-directory...
```

**Inputs.**
- A directory stands for the files in it and below it whose extension is one of the formats above or an archive's. Office lock files (`~$...`) are skipped.
- A file named on the command line is read whatever its name: its format is decided by its extension when that is one of the formats above (an Office 97-2003 extension by the bytes, as above), and otherwise by its bytes. Standard input is decided by its bytes alone.
- `-` is standard input. Standard input, a pipe or a device named as a file is read into memory, up to `-max-input-bytes` (1 GiB by default).

**Output.**
- With one input that is not an archive, the JSON is indented.
- Otherwise each document is one line (JSON Lines), **in the order of the inputs and of the members of each archive**, whatever order the workers finish in.
- `-dir DIR` writes each document to a file of its own instead, in a tree that mirrors the inputs: `DIR/sub/a.pdf.json`, or `DIR/data.zip/reports/q3.pdf.json` for an archive member. Nothing is written outside `DIR`, whatever a member's name says. Names are made ones every system can create: characters Windows forbids become `_`, a trailing dot or space is replaced, and a device name such as `CON` or `NUL` gets a leading `_`. Where the file system ignores case (Windows, macOS), a document whose file would differ from another's only in case is written with `~2` (`~3`, ...) before its extension, and noted on standard error.
- Interrupting the run (Ctrl-C) stops it; a second interrupt ends it at once.
- Only documents go to standard output. Errors, and a note for each document with an error-level warning, go to standard error, with a summary line at the end. The exit status is 1 if any input or member could not be read, and 2 for a usage error.

| Flag | |
|---|---|
| `-format json\|markdown\|text` | what to print (default `json`) |
| `-o FILE` | write to a file instead of standard output |
| `-dir DIR` | one file per document, in a tree under `DIR` |
| `-j N` | files read at once (default: the number of CPUs). With more than one, a library that would also read one file's pages in parallel reads them one at a time |
| `-images none\|meta\|data` | images: none, a block for each (default), or with their bytes |
| `-spans` | inline styling, links, and declared display of ranges of text |
| `-cells` | the cells of spreadsheets with their types and formulas |
| `-password` | for encrypted files |
| `-password-env NAME` | the password, from the environment variable `NAME`: a command line can be read by every user of the machine, the environment only by its own |
| `-key FILE` | a private key (RSA; PEM or DER, PKCS #1 or #8) for a file encrypted for a certificate (an Office file, a PDF with the public-key security handler) and for encrypted files embedded in it; may be given more than once (`Options.Keys`, read by go-fast-core's `AddKeyFlag`, as the go-fast-ooxml and go-fast-pdf commands read it) |
| `-charset LABEL` | the character set (`shift_jis`, `gbk`, `windows-1250`, ...) of text that declares none and whose set is not certain from its bytes; without it such a text file is not read, and text in a message has U+FFFD |
| `-xml-profile FILE` | a go-fast-xml profile file (see its `PROFILE_FORMAT.md`), tried before the built-in profiles and chosen, as they are, by the root element, so it is safe in a batch of any formats; may be given more than once (`Extractor.XMLProfiles`) |
| `-xml-attributes=false` | in XML no profile fits, leave out the note go-fast-xml makes of each attribute, for data-style XML (`Extractor.XMLAttributes`) |
| `-max-input-bytes`, `-max-decoded-bytes`, `-max-text-bytes`, `-max-depth` | core's limits (`gofastcore.Limits`), for every document; `-max-input-bytes` also bounds standard input and pipes |
| `-max-member-bytes`, `-max-archive-bytes`, `-max-memory-bytes` | the archive bounds above |
| `-quiet` | say nothing about files that were read |
| `-envelope` | for programs that run `gofast`: a JSON line for each input, in order, naming the path given, `{"path":...,"document":{...}}` (with `-format markdown` or `text`, `"markdown"` or `"text"` and a string), `{"path":...,"error":{"kind":...,"message":...}}` for one that could not be read (`kind`: `not_found`, `malformed`, `unsupported`, `password_required`, `wrong_password`, `key_required`, `limit_exceeded`, or `failed`), `{"path":...,"skipped":...}` for an archive member not read. Without it, a failure is only a message on standard error, and a document names only its file. Not with `-dir` |
| `-version` | print the version |
| `-furniture`, `-stored[=kinds]`, `-part-markers`, `-exclude-display[=reasons]`, `-children` | the render flags every go-fast command shares; they affect Markdown and text only |
| `-loc-markers` | in Markdown and text, a line before each block with its place (part, then page, box, cell range, member, byte offset and length, characters, anchor, as the JSON gives them), so that a chunk keeps its citation |
| `-children=separate` | each embedded document, at any depth, is written as a document of its own after its parent (JSON: a line each, also for one input; under `-dir`, in its parent's file), with `source.origin`: its path among the children ("3.1"), its parent's name, and where it stands in the parent: the part and the place (bytes, member, page area) the library gives |

## The package

```go
e := &gofast.Extractor{}
doc, err := e.Extract(ctx, r, size, &gofastcore.Options{Name: "report.pdf"})
```

- `Detect(name, mimeType, r, size)` says where an input goes (a `Kind`: a library and a format).
- `Extractor.Extract` reads any input; when `Options.Child` is unset, embedded documents are read by `Extractor.Child`.
- `Extractor.Child` is a `gofastcore.ChildFunc` that any library's `Options.Child` can be set to.
- `Extractor.Walk` calls a function for each file of an archive, with the bounds above, for a program that reads members as documents of their own, as the command does.

The go-fast libraries never import each other; this module imports them all. It requires each at a tagged release.

## Before a release

`go run ./internal/corpusdiff -base v0.6.6` compares what a release and the code here give for every file of the public test corpus (`GOFAST_CORPUS`, else `../.testdata/corpus`), in JSON and in Markdown (`-spans` adds JSON with spans). It counts the files that changed in each folder; the development files that changed are named, and `-out dir` keeps what each build gave for them. Held-out files are only counted. The code here is built with the environment's `GOWORK`, so a workspace can bring in libraries not yet released. Each library's CI also runs staticcheck, govulncheck (weekly as well) and an API comparison with its last release: an incompatible change needs a new minor version in the CHANGELOG.

## Not read yet

- Images, audio and video. The series reads no text from pixels or sound.
- zip members compressed with methods other than stored and deflated, and encrypted zip members.

## Licence

MIT; see [`LICENSE`](LICENSE).
