# Changelog

## v0.9.0 (2026-12-10)

- **Pins the libraries' releases of 2026-12-10.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.6.4 (from v0.5.0; schema 0.4 unchanged): the XML scanner the XML readers share counts what breaks a rule of XML that it reads past, which the readers report in `input.repaired`; it cuts a tag, processing instruction or reference longer than its 16 MiB token limit there, with `limit.exceeded`, and reads on, where the rest of the part was lost; and it passes over a document type declaration out of place, and reads a quoted literal of one that holds a `<` to its closing quote.
  - go-fast-pdf v0.13.0 (from v0.12.0): XMP metadata, XFA forms and XPS parts report what breaks a rule of XML and pass over a document type declaration, where it stopped them; where `-max-decoded-bytes` and `-max-text-bytes` cut a PDF or XPS document, the output no longer depends on the number of workers; links in the cells of tables are kept; the scripts of Rendition actions and XFA templates are read or counted; every bound on links, names, patterns and associated files counts what it leaves out.
  - go-fast-ooxml v0.15.0 (from v0.14.0): a part with a document type declaration that declares anything is read, not lost (`part.failed` before), and an Office document saved as one XML file with one is read, not refused (see below); a relationships part that breaks off is named in `input.stream_damaged`; a tag longer than 16 MiB, or XML nested deeper than 512 elements, no longer loses the rest of the part; `MACROBUTTON` and `PRINT` fields, links to `javascript:` and `vbscript:` addresses and ActiveX controls count as active content, `DATABASE` and `RD` fields as outside references.
  - go-fast-msbin v0.13.0 (from v0.12.0): the same fields and script links in Word 97-2003 documents, and ActiveX controls in every format; every form field of a Word document names its field, a ticked check box says so, and the macros run when a field is entered and left are given; a Word 6/95 paragraph given without its number, a Word 6/95 template's AutoText and its WordBasic macros are counted; what an action of a presentation would run is read as text.
  - go-fast-odf v0.12.0 (from v0.11.0): what breaks a rule of XML is reported; XML nested deeper than 512 elements no longer loses the rest of the stream; what active content runs or does is given as text, and what cannot be is counted in `input.unread_content`; every block of the stored part, a header or footer laid out as a table and a tracked deletion's note record their location.
  - go-fast-rtf v0.12.0 (from v0.11.0): `MACROBUTTON` and `PRINT` fields, links to script addresses and form fields' entry and exit macros count as active content, `DATABASE` and `RD` fields as outside references; a form check box gives its state and every form field its name; the tracked-changes warning counts "1 insertion", not "1 insertions".
  - go-fast-html v0.16.0 (from v0.15.0): **an SVG image without an XML declaration is read as markup** (D3), its text and not its tags, named `.svg` or not; the code of event handler attributes and of script addresses is read as text into the stored part; a script counts as active content only when code of it is read (one only loaded from an address is an outside reference); a script in a `data:` address is read; an `applet` is an outside reference. It removes the deprecated constants `WarnNestingFlattened` and `WarnMetadataTruncated`, which this module never named.
  - go-fast-email v0.12.0 (from v0.11.0): **a bounce's delivery report is read by go-fast-email itself.** The delivery status (`message/delivery-status`) and the header of the message returned (`text/rfc822-headers`) of a `multipart/report`, and their UTF-8 forms, were handed to this module, which read the status as plain text and the header as a message; each is now an embedded document of format `eml` with one `message` part: the status a paragraph for each group of fields (the report's, then each recipient's), every field in the metadata; the header returned as a message's header, its media type `text/rfc822-headers`. The same in an Outlook message and a TNEF stream.
  - go-fast-xml v0.17.0 (from v0.16.0): what breaks a rule of XML that was read past with no repair is reported in `input.repaired`; a tag longer than 16 MiB is cut and the document read on; a document type declaration whose identifier holds a `<` is read to its end.
- **An Office document saved as one XML file with a document type declaration that has an internal subset, or with two, goes to go-fast-ooxml** (Flat OPC, Word 2003's XML document, Excel 2003's XML spreadsheet). It went to go-fast-xml, as go-fast-ooxml refused it before v0.15.0, and was read as generic XML, its entities expanded; go-fast-ooxml now reads it as the Office document it is, passes the declaration over, keeps a reference to an entity it declares as written (`&e;`) and says so with `input.repaired`. The root is now found with go-fast-core's XML scanner, as go-fast-ooxml finds it (its `internal/xmlroot`), so that what is sent there is what it reads, comments and processing instructions inside an internal subset included. `TestDetectOfficeXML` (its two cases of such files now expect go-fast-ooxml; new cases: a quote in a comment of the subset, a `<` in an identifier, Flat OPC, UTF-16, and a subset before another root or one too long, which stay with go-fast-xml), `TestOfficeXMLWithSubset`, `TestSVGWithoutDeclaration`.
- Over the shared corpus (10,313 dev and 3,414 held-out files, held-out run and counted only), against the main branch on the libraries of v0.8.3, with `corpusdiff`: the exit status and messages are the same for every file; JSON changes in 53 dev and 15 held-out files, JSON with spans in 54 dev and 15 held-out, Markdown in 1 dev file and no held-out one. By library, in the dev files: go-fast-html, 17 HTML pages, 1 MHTML page, 1 EPUB and 4 feeds (the HTML go-fast-xml hands it), in `input.active_content` (scripts only loaded from an address no longer counted) and in the stored part (the code of event handlers, `javascript:` addresses and a script in a `data:` address, read as text); go-fast-odf, 22 OpenDocument files, the blocks of their stored part now with their location, and in 3 presentations, 1 spreadsheet and 1 text the code of an event listener, a macro or a script file read as text into it; go-fast-xml, 5 XLIFF files, whose `input.repaired` now also counts what breaks a rule of XML (characters XML does not allow, a prefix not declared, an XML declaration naming an encoding the file is not in); go-fast-ooxml, 2 damaged Visio files, whose `input.repaired` does the same; go-fast-rtf, 1 RTF file, whose form check box says `checked` (the one Markdown change). go-fast-pdf, 1 XPS document, in JSON with spans only: 44 cells of its tables gain the link they hold (`table.cells`). The held-out files that change are of the same kinds (6 HTML, 1 MHTML, 2 flat OpenDocument, 4 OpenDocument text, 2 feeds). No PDF, other XPS, Office 97-2003, other Office Open XML, email or archive file changes; no file of the corpus is a bounce or an Office document saved as XML with an internal subset.
- The README's status line names v0.9.0 and the version of each library it pins.
- **An archive cut by the decode limit says so in core's words**: its `limit.exceeded` is worded by go-fast-core's `DecodeLimitMessage`, as every library's is: "the limit on decoded bytes (Limits.MaxDecodedBytes) was reached; the rest of the archive was not read", where it said "the limit on decoded bytes was reached; ..." without naming the limit. `TestArchiveDecodeLimitMessage`.

## v0.8.3 (2026-12-08)

The command and the libraries as in v0.8.2.

- **The packages' descriptions are reworded**: npm, PyPI, the Homebrew cask, the Scoop manifest and the `.deb` and `.rpm` packages now say "Extract text and tables from PDF, Office, OpenDocument, email, HTML, XML and more, each block traced to its source", and the npm and Python READMEs open the same way.
- CI fails on phrasing these projects no longer use (`.github/banned-phrases.txt`).

## v0.8.2 (2026-12-08)

The command and the libraries as in v0.8.1.

- **npm: the platforms' packages are in the go-fast-docs organisation's scope**, `@go-fast-docs/linux-x64`, `@go-fast-docs/linux-arm64`, `@go-fast-docs/darwin-x64`, `@go-fast-docs/darwin-arm64`, `@go-fast-docs/win32-x64` and `@go-fast-docs/win32-arm64`, as esbuild's are in its own; the package to install is still `go-fast-docs`. npm's spam detection refused the name `go-fast-docs-win32-x64` at v0.7.4, v0.8.0 and v0.8.1, so `go-fast-docs` itself was never published, and nothing could install the four unscoped packages that were (`go-fast-docs-linux-x64`, `-linux-arm64`, `-darwin-x64`, `-darwin-arm64`); they are deprecated.

## v0.8.1 (2026-12-08)

The command and the libraries as in v0.8.0.

- **Linux packages**: each release has a `.deb` and an `.rpm` for amd64 and arm64 (`sudo apt install ./gofast_0.8.1_amd64.deb`, `sudo dnf install ./gofast-0.8.1-1.x86_64.rpm`), which install `gofast` in `/usr/bin` and its licence, notice and readme in `/usr/share/doc/gofast`. They are in the checksums and the attestation with the archives. Each pull request installs both, runs the command and removes them.
- **Scoop**, on Windows: `scoop bucket add aoshei https://github.com/AOShei/scoop-bucket`, then `scoop install aoshei/gofast`. The release writes the manifest to the bucket, as it writes the Homebrew cask to the tap.

## v0.8.0 (2026-12-08)

- **The module moved to `github.com/go-fast-docs/go-fast`**, with the repository, which is now in the go-fast-docs organisation: `go install github.com/go-fast-docs/go-fast/cmd/gofast@latest`. Earlier versions stay available under the old path, `github.com/AOShei/go-fast`, from the Go module proxy. Releases, Homebrew (`brew install AOShei/tap/gofast`), PyPI and npm keep their names.
- Pins the libraries at their new paths: go-fast-core v0.5.0, go-fast-pdf v0.12.0, go-fast-ooxml v0.14.0, go-fast-msbin v0.12.0, go-fast-odf v0.11.0, go-fast-rtf v0.11.0, go-fast-html v0.15.0, go-fast-email v0.11.0 and go-fast-xml v0.16.0, each the move of the version pinned before. What the command writes is unchanged: over the shared corpus (10,313 dev and 3,414 held-out files, held-out run and counted only), against v0.7.4, JSON, JSON with spans and Markdown are the same for every file, with the same exit status and messages.
- **Attestations**: from this release, `gh attestation verify <file> -R go-fast-docs/go-fast`. Those of v0.7.0 to v0.7.4, made before the move, are held under the repository's former owner: `gh attestation verify <file> --owner AOShei`.
- The Python and npm packages' links (homepage, source, changelog) name the new repository.
- **The README no longer says the Node.js package is on npm from v0.7.4.** v0.7.4 published four of its seven packages: npm has not yet accepted the name of the package for Windows on x86-64, and the packages for Windows and `go-fast-docs` itself are published once it has.

## v0.7.4 (2026-12-07)

The command and the libraries as in v0.7.3.

- **The npm package is published.** v0.7.3's release did not reach npm: it named each package's file as `npm-packages/<file>.tgz`, which npm takes for a GitHub repository (`user/repo`), and nothing was published. The release now runs `npm/publish.sh`, which names them `./npm-packages/...`, and each pull request runs the same script with `--dry-run`, so the step is checked before a release. v0.7.3 is on PyPI and Homebrew as released; on npm the first version is v0.7.4.

## v0.7.3 (2026-12-07)

The command and the libraries as in v0.7.2.

- **Node.js: `npm install go-fast-docs`**, for Linux, macOS (13 or later) and Windows, on x86-64 and arm64, Node 22 or later, with types for TypeScript. As the Python package does, it runs the `gofast` binary of its version: `extract(path)` and `extractBytes(data)` give a promise of the document (the JSON model as an object, or Markdown or text), `extractMany(paths)` an async iterator over many through one command, as they are read, each with its error if it has one; errors are classes named by their kind (`NotFoundError`, `MalformedError`, `PasswordRequiredError`, ...). The binary is in one package per platform (`go-fast-docs-linux-x64`, ...), which npm installs as an optional dependency on that platform only; `npx gofast` is the command. Each release builds the packages from its archives (`npm/build_packages.py`) and publishes them to npm with provenance; each pull request builds them and runs the package's tests on Linux (x86-64 and arm64), macOS and Windows, with Node 22 and the current Node. [npm/go-fast-docs/README.md](npm/go-fast-docs/README.md).

## v0.7.2 (2026-12-07)

The libraries as in v0.7.1. Without the two new flags, the command writes what it wrote.

- **Python: `pip install go-fast-docs`** (`import gofast`; PyPI refused `go-fast` as too close to an existing `gofast`), for Linux, macOS (13 or later) and Windows, on x86-64 and arm64, Python 3.10 or later. A wheel for each platform carries the `gofast` binary of the release and runs it: `extract(path)` gives a document (the JSON model as a dict, or Markdown or text), `extract_bytes(data)` one from its bytes, `extract_many(paths)` many through one command, as they are read, each with its error if it has one; errors are exceptions named by their kind (`NotFound`, `Malformed`, `PasswordRequired`, ...). Installing it installs the command too. Each release builds the wheels from its archives (`python/build_wheels.py`) and publishes them to PyPI by Trusted Publishing, with no token stored; each pull request builds them and runs the package's tests on Linux (x86-64 and arm64), macOS and Windows, with Python 3.10 and 3.14. [python/README.md](python/README.md).
- **`-envelope`**, for programs that run the command: a JSON line for each input, in order, with the path as given and the document, or the error and its kind (`not_found`, `malformed`, `password_required`, ...), or why an archive member was skipped. Without it, a failure is only a message on standard error, and a document names only its file, not its directory.
- **`-password-env NAME`**: the password from an environment variable, which only the user who runs the command can read, where a command line can be read by every user of the machine. The Python package passes passwords so.
- The release notes are checked in a job of their own, so that a failed check does not hold back the Python package.

## v0.7.1 (2026-12-07)

The same code and libraries as v0.7.0; what changes is how it is published.

- **Homebrew, on macOS**: `brew install AOShei/tap/gofast`. Each release writes the cask to [AOShei/homebrew-tap](https://github.com/AOShei/homebrew-tap); it takes the macOS archives only. The binaries are not signed by Apple yet, so the cask removes the mark macOS puts on what is downloaded.
- **Release notes**: v0.7.0 was published with none, as `changelog: disable` in `.goreleaser.yaml` also skips reading the notes given; they were put on the release by hand. The release workflow now fails if a release's notes are not its section of this file.

## v0.7.0 (2026-12-07)

Pins go-fast-core v0.4.10, go-fast-xml v0.15.0 and go-fast-pdf v0.11.4; the others as in v0.6.8. The libraries' changelogs have the detail.

- **Binaries.** From this release, each version tag builds `gofast` for Linux, macOS and Windows, on amd64 and arm64, and publishes it on the releases page with SHA-256 checksums and a build-provenance attestation (`gh attestation verify <archive> -R AOShei/go-fast`); the release notes are the version's section of this file. README, "Install". The macOS binaries are not signed by Apple yet. The configuration (`.goreleaser.yaml`) is checked and every platform built on each pull request.
- **XML: the element path is in `loc.element`, not `attrs.element`** (go-fast-xml v0.15.0, on go-fast-core v0.4.10's new `Location.Element`). A program that reads the JSON of an XML document's blocks finds the path there. The reason is memory: the generic reader gave every block a map for it, which cost more than the block (a 16 MiB file of short paragraphs peaked at 356 MiB, now 232 MiB).
- **PDF**: two cleanups, the same output (go-fast-pdf v0.11.4).
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.8, with `corpusdiff`: Markdown the same for every document, the same exit status and messages. JSON and JSON with spans change in 1,905 dev documents, all XML, and in 634 held-out documents, XML and one EPUB; with go-fast-xml held at v0.14.1 no EPUB changes, so its change, like the XML ones, is the path moved. go-fast-xml's own comparison over the corpus's XML (9,335 dev and 3,084 held-out files), with the path moved back, found no other difference.

## v0.6.8 (2026-12-07)

Pins go-fast-core v0.4.9, go-fast-msbin v0.11.1, go-fast-odf v0.10.3, go-fast-html v0.14.6, go-fast-xml v0.14.1, go-fast-email v0.10.5, go-fast-ooxml v0.13.4 and go-fast-pdf v0.11.3; go-fast-rtf as in v0.6.7. The libraries' changelogs have the detail.

- **A small file that stands for far more costs memory in proportion to the limits, not to what it stands for**, in every library. go-fast-core's new `limittest` holds one rule for all of them: an input that stands for at least 1,600 MiB (decompressed, repeated, expanded, declared), read under a limit of 4 and of 16 MiB, may hold at most 16 times the limit and 32 MiB. Each library's `TestAmplification` holds its cases; where a reader held what the input stands for (a sheet's cells reserved by its declared size, a formula shared by every cell, empty slides, entity expansions of markup, fonts and pages decoded side by side, a Markdown paragraph rendered whole), it now holds memory by the limit and says where it was cut. With several workers, a document a limit cuts is cut at the same place as with one (msbin, ooxml, pdf).
- **Defects found on the way**: with `-cells`, a cell of a Word 97-2003 workbook no longer carries the formula of the cell before it (msbin); a presentation's damaged compressed object is damaged, not over the limit (msbin); an embedded file a limit stops is `limit.exceeded`, not `child.failed` (odf); an Outlook property stream the file cannot give in full is reported (email); a PDF whose first page passes the limit keeps that page, cut (pdf).
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.7, with `corpusdiff`: Markdown the same for every document, the same exit status and messages; JSON and JSON with spans the same but for one held-out Outlook message, whose change comes from go-fast-email v0.10.5 (with email at v0.10.4 and the rest as here, none changes) and is in JSON only, as go-fast-email's reported damaged property streams and listed attachment sizes are.

## v0.6.7 (2026-12-07)

Pins go-fast-msbin v0.11.0; the others as in v0.6.6. The libraries' changelogs have the detail.

- **Word 6/95 numbered paragraphs have their numbers** (msbin v0.11.0, part of msbin #58): a paragraph of a numbered list is a list item with its number (`1.`, `1)`, `(C)` and so on), counted as Microsoft Word counts them; where Word's counting was not seen, the paragraph has no number rather than a guessed one. Outline levels and heading-style numbering stay unnumbered. **Changes JSON and Markdown output** of Word 6/95 documents with numbered lists.
- A tar member of the old regular-file type is read as it was: `archive/tar` gives it as a regular file. Output unchanged.
- For whoever releases: `internal/corpusdiff` compares a release with the code here over the shared corpus (see the README), and every library's CI now runs staticcheck, govulncheck and an API comparison with its last release.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.6, with `corpusdiff`: JSON, JSON with spans and Markdown the same for every document, the same exit status and messages. It holds no `.doc` file; over msbin's 904 `.doc` files, 6 change in all three outputs, the same 6 as in msbin's own check (5 dev, 1 held-out).

## v0.6.6 (2026-12-05)

Pins go-fast-core v0.4.8, go-fast-html v0.14.5, go-fast-msbin v0.10.1, go-fast-rtf v0.10.2, go-fast-xml v0.14.0 and go-fast-email v0.10.4; the others as in v0.6.5. The libraries' changelogs have the detail.

- **An NITF image's attributes carry the profile's prefix** (xml v0.14.0): `mime-type`, `height`, `width` and the other `media-reference` attributes are now `nitf.mime_type`, `nitf.height`, `nitf.width` and so on, also for NITF inside a NewsML-G2 item. **Changes JSON output** of NITF files with images.
- **A multipart/related message's `start` parameter is read after the 64th parameter** (core v0.4.7, email v0.10.4), so the root is the part it names.
- **A header of encoded words that never end is read faster** (core v0.4.8): the search for a word's end stops at the first space; 120,000 such words take 4.3 ms where they took 32 ms (amd64; 12 ms where 467 ms on 386). Output unchanged.
- **Word 6/95 footnotes and endnotes have their place, and DDE fields and the document's bounds are said** (msbin v0.10.1). In every Word document, fields nested more than 64 deep cost a bit each (200,000 nested fields: 80 s to 0.04 s); a link nested that deep is not given.
- **EPUB member names and media types holding control characters** are cleaned (html v0.14.5). **In an RTF document that encapsulates HTML, an object's picture names its own embedded document** (rtf v0.10.2), not the one before it.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.5: Markdown the same for every document, the same exit status and messages; JSON differs in 5 NITF files (2 dev, 3 held-out), their images' attribute keys only. It holds no `.doc` file, so msbin's Word changes are checked in msbin.

## v0.6.5 (2026-12-04)

Pins go-fast-core v0.4.6 and every library at its latest: go-fast-pdf v0.11.2, go-fast-ooxml v0.13.3, go-fast-msbin v0.10.0, go-fast-odf v0.10.2, go-fast-rtf v0.10.1, go-fast-email v0.10.3, go-fast-html v0.14.4, go-fast-xml v0.13.1. The libraries' changelogs have the figures.

- **Word 6/95 documents give their headers and footers, comments, field codes and links** (msbin v0.10.0), as Word 97 to 2003 documents do; each run is decoded in its font's code page. Their list numbers stay unread (msbin #58).
- **A name from a file is given as a path only if it is text** (core v0.4.6's `PathOK`): a part, member, storage or stream whose name holds a control character (C1, or U+0000) is read and gives no path, where some gave one that `Validate` refuses (ooxml, msbin, email, html; found by fuzzing). An EPUB's embedded file is named without such characters.
- **Non-ASCII text is cleaned faster** (core v0.4.5): French about a fifth faster to clean, CJK twice as fast; the text the same.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.4: JSON and Markdown the same for every document, the same exit status and messages. It holds no `.doc` file, so msbin's Word 6/95 changes are measured on msbin's own corpus (17 dev and 5 held-out Word 6/95 documents change).

## v0.6.4 (2026-12-04)

Pins go-fast-core v0.4.4, go-fast-html v0.14.2 and go-fast-xml v0.13.0; the others as in v0.6.3.

- **A formula's number is in the Markdown and text** (core v0.4.4): after the formula in text, and after the display in Markdown (inside it, as `\tag*`, for LaTeX). **Changes Markdown and text output** of numbered formulas.
- **HTML reads each element's attributes twice less** (html v0.14.2): 0.7% faster, its text the same.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.3: JSON the same for all 13,710 documents, the same exit status and messages; Markdown changes in 5 JATS articles, their numbered equations.

## v0.6.3 (2026-12-04)

Pins go-fast-core v0.4.3 and go-fast-xml v0.12.0; the others as in v0.6.2.

- **A paragraph's marker is in the Markdown and text** (core v0.4.3): the labels XML profiles keep as markers (legislation's subsection numbers, patent paragraph numbers, abstract labels, speakers in plays, figure labels, Service Public's boxes) were in the JSON and missing from the rendered text. **Changes Markdown and text output** of XML files with such labels.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.2: JSON the same for all 13,710 documents, the same exit status and messages; Markdown changes in 3,273 XML files, those with such markers.

## v0.6.2 (2026-12-04)

Pins go-fast-ooxml v0.13.1, go-fast-msbin v0.9.0, go-fast-rtf v0.10.0 and go-fast-xml v0.11.0; the others as in v0.6.1. The libraries' changelogs have the figures.

- **The picture an embedded object shows names its document** (`Attrs["child"]`) in Word 97-2003 documents and RTF files too, as in .docx and ODF; **an object of a workbook says which sheet and cell it stands at** (`Source.Origin`).
- **go-fast-xml's `children` numbers documents from 1**, as `child` does everywhere. **Changes output** of XML files with embedded documents: each value is one more.
- **A large Word document takes half the memory to read** (go-fast-ooxml v0.13.1; output unchanged).
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.1: the same documents (13,710), blocks, children (8,817), exit status and messages; 17 more pictures name their object's document; XML files' `children` values one more.

## v0.6.1 (2026-12-04)

The first tagged release since v0.5.0: v0.6.0 (below) was not tagged, and ships here. Pins go-fast-core v0.4.2, go-fast-pdf v0.11.1, go-fast-html v0.14.1, go-fast-ooxml v0.13.0, go-fast-msbin v0.8.0, go-fast-odf v0.10.1, go-fast-rtf v0.9.1, go-fast-email v0.10.1 and go-fast-xml v0.10.1. The libraries' changelogs have the figures. With it, all ten fixes of the source-traceability audit are in the command.

- **`-loc-markers`** (core v0.4.2, fix 4): in Markdown and text, a line before each block with its place, its part and its location as the JSON gives it (`<!-- loc page 3 bbox=72,90.5,540,130 -->`, `[loc body 1 offset=1234 length=310]`), so that chunks of the rendered text keep their citations.
- **Table rows placed** (fix 8): each row of an HTML or Markdown table has its bytes, each row of a PDF or XPS table its box (`Table.RowLocs`), as CSV, JSON, YAML and XML rows already had.
- **Chart columns name their cells** (fix 10): `Table.ColLocs` gives each column of a chart's table the range it plots (`Sheet1!$B$2:$B$9`), in `.xlsx`, `.docx`, `.pptx` (naming the embedded workbook) and `.xls`.
- **Every attached file of a PDF gives its data's bytes** (pdf v0.10.1), so a file attached to the whole document (a Factur-X invoice's XML) is placed too.
- **PDF and XPS coordinates to two decimals** (pdf v0.11.1): 0.01 point, under a pixel at any resolution.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.0: the same documents (13,710), blocks, children (8,817), exit status and messages; every child now says where it stands (8,817, the 4 Factur-X invoices' XML the last); 3,639 more table rows placed.

## v0.6.0 (2026-12-04)

Pins go-fast-core v0.4.1, go-fast-email v0.10.0, go-fast-html v0.13.0,
go-fast-odf v0.10.0, go-fast-ooxml v0.12.0, go-fast-pdf v0.10.0,
go-fast-rtf v0.9.0, go-fast-msbin v0.7.0 and go-fast-xml v0.10.0. The
libraries' changelogs have the figures.

- **Every embedded document says where it stands in its parent** (`Source.Origin`; the source-traceability audit's fix 9), as each library gives it: a mail part's bytes or Outlook storage; a PDF attachment's page and annotation area; an Office or EPUB member; an ODF frame's bytes; a `.doc`/`.xls` object's storage, a `.ppt` object's slide; an RTF `\object` group's bytes; an MHTML part's bytes; an XML element's bytes and anchor. **A member of a zip, tar or gzip archive gives its path in the archive** (`Loc.Path`). Over the shared corpus, every embedded document but 4 has one: the Factur-X/ZUGFeRD invoices attached to a whole PDF, on no page.
- **`-children=separate`** writes each embedded document, at any depth, as a document of its own after its parent, with `source.origin` (its path among the children, its parent's name, its place); JSON is then a line a document, also for one input, and under `-dir` the documents follow their parent in its file. `TestChildrenSeparate`.
- Over the shared corpus (dev and held-out, held-out run and counted only), the whole folders against v0.5.0: the same documents (13,710), children (8,817), exit status and messages; 8,813 children now say where they stand.

## v0.5.0 (2026-12-03)

Pins go-fast-core v0.3.4, go-fast-email v0.8.0, go-fast-html v0.12.0,
go-fast-odf v0.8.0, go-fast-msbin v0.5.2, go-fast-ooxml v0.10.2 and
go-fast-pdf v0.9.5; go-fast-rtf v0.7.1 and go-fast-xml v0.9.1 as before.
The libraries' changelogs have the figures.

- **`-key FILE`**: a private key for files encrypted for a certificate (Office files, PDFs with the public-key security handler), passed as `Options.Keys` to every library and to embedded documents; go-fast-core's `AddKeyFlag`, as every go-fast command now has it (audit U-5).
- **Every block of an `.eml` or `.mbox` file records its location in the file** (email v0.8.0): `Loc.Offset` and `Loc.Length`, its bytes, for its body text and its header fields.
- **EPUB traceability** (html v0.12.0): each chapter has its member path (`Part.Path`); a link inside the book names the member and id it points to; endnotes gathered in a chapter of their own take their mark from their first reference; with `-spans`, ids inside paragraphs are span anchors, so that a reference and its note link to each other both ways. **Changes output** of EPUBs.
- **A document held whole in a flat ODF file is extracted** (odf v0.8.0) and listed with the embedded documents, where it was counted as unread.
- **Word 95 files with extended characters are read in full** (msbin v0.5.2), where they gave half their text.
- **An Outlook item whose details are not read says so** (email v0.7.2): a calendar item, task, contact or contact list in a `.msg` or `winmail.dat` gives `input.unread_content`.
- Over the shared corpus (13,727 files; held-out run and counted only), one file per run, JSON and Markdown, against v0.4.2: same exit status in every run, and no other change than these. JSON differs for 88 dev `.eml`/`.mbox` files (their places in the file), 15 dev EPUBs, 2 dev `.msg` files with an attached message (its places) and 2 with an Outlook contact or task (the warning); Markdown only for the 2 dev EPUBs with endnotes in a chapter of their own (their marks). Held-out: 23 mail, 10 EPUB (3 in Markdown), 1 `.msg`.

## v0.4.2 (2026-12-03)

Pins go-fast-pdf v0.9.4; the other modules are as in v0.4.1 (go-fast-core
v0.3.1, go-fast-ooxml v0.10.1, go-fast-msbin v0.5.1, go-fast-odf v0.7.1,
go-fast-rtf v0.7.1, go-fast-html v0.11.1, go-fast-email v0.7.1,
go-fast-xml v0.9.1). What changes is go-fast-pdf's; its changelog has
the figures.

- **Scanned PDFs have their structure found** (pdf v0.9.2): the text an OCR layer draws with no ink gets headings, tables, lists, footnotes and running headers and footers, and keeps its `no_ink` reason.
- **No empty tables, rows or columns** (pdf v0.9.2): glyphs that hold only white space are in no cell of a table found by alignment.
- **A tagged PDF's paragraphs end paragraphs where a sentence ends** (pdf v0.9.3): the structure tree's P parts the layout's paragraphs only where the line before ends a sentence.
- **Running headers and footers that a PDF declares are taken as declared** (pdf v0.9.4): Pagination artifacts in the top or bottom tenth of a page are headers and footers with origin native, a single page read by itself too.
- Over the shared corpus (13,727 files, held-out files run and counted only), one file to a run, as JSON and as Markdown, this release and v0.4.1 write the same standard output, exit status and standard error for every file but two: the XPS specification (dev), whose tables are found as pdf v0.9.2 records, and one held-out file.

## v0.4.1 (2026-12-03)

Pins go-fast-core v0.3.1, go-fast-pdf v0.9.1, go-fast-ooxml v0.10.1,
go-fast-msbin v0.5.1, go-fast-odf v0.7.1, go-fast-rtf v0.7.1,
go-fast-html v0.11.1, go-fast-email v0.7.1 and go-fast-xml v0.9.1.
The output is unchanged.

- **An embedded PDF is read in place, without a second copy.** A file that a library decodes or reads into a buffer of its own (an email's base64 or quoted-printable attachment, an Outlook message's attached file, an Office or OpenDocument file's embedded object, an EPUB member, an MHTML part, an XML invoice's attached PDF) is handed over with core's `OwnedBytes`, and go-fast-pdf reads it where it is. Over 1,089 emails each carrying one PDF of go-fast-pdf's tuning set as a base64 attachment, 15.0% fewer bytes are allocated (16.2% over the 561 held-out PDFs, run and counted only), time within 1%.
- **XML read with a profile keeps less memory:** go-fast-xml gives a document a profile reads a smaller first room for its blocks (one block per 256 bytes of input, was 128). Over the corpus's XML read with profiles, the documents keep 6.9% less memory; time within noise.
- Over the shared corpus (13,727 files, held-out files run and counted only), the 1,650 emails above and the Office files with an embedded PDF, one file to a run, as JSON and as Markdown, this release and v0.4.0 write the same standard output, exit status and standard error for every file.

## v0.4.0 (2026-12-03)

Pins go-fast-core v0.3.0 (schema 0.4), go-fast-pdf v0.9.0, go-fast-ooxml
v0.10.0, go-fast-msbin v0.5.0, go-fast-odf v0.7.0, go-fast-rtf v0.7.0,
go-fast-html v0.11.0, go-fast-email v0.7.0 and go-fast-xml v0.9.0.

- **Breaking, in the JSON: a code block's language is `"language"` on the block, where it was `attrs.language`** (core's `Block.Language`, schema 0.4), from every library that gives one: HTML, Markdown, notebooks, front matter, JSON and YAML, subtitles, and the scripts and macros stored in PDF, Office, OpenDocument and XML files. A block with no other attribute has no `attrs`. `schema_version` is `"0.4"`. The Markdown is unchanged.
- **RTF is read faster:** go-fast-rtf's lexer fills one token in place and decodes pictures' hexadecimal data with a table (its changelog has the figures). HTML's structured data (JSON and YAML) is faster too, as its blocks no longer build an `attrs` map.
- Over the shared corpus (13,727 files, held-out files run and counted only), one file to a run, as JSON and as Markdown, this release and v0.3.0 write the same Markdown, exit status and standard error for every file, and the same JSON for every file once v0.3.0's `attrs.language` is read as `language` and its `schema_version` as `"0.4"`: 9,909 code blocks carry a language.

## v0.3.0 (2026-12-02)

Pins go-fast-core v0.2.5, go-fast-pdf v0.8.0, go-fast-ooxml v0.9.0,
go-fast-msbin v0.4.0, go-fast-odf v0.6.0, go-fast-rtf v0.6.0,
go-fast-html v0.10.0, go-fast-email v0.6.0 and go-fast-xml v0.8.0: the
post-release performance round of every library, with the same output.
What each library changes is in its changelog. Over the shared corpus
(13,727 files, held-out files run and counted only), as JSON and as
Markdown, one file to a run, this release and v0.2.0 write the same
standard output, the same exit status and the same standard error but
for the seconds of the last line, in all 54,908 runs. `gofast -j 1
-quiet` over the whole corpus as JSON with `GOMAXPROCS=1`, every
instruction of the process, best of 3: 213.7 billion instructions with
v0.2.0, 147.7 billion with this release (-30.9%), most of it the JSON
writing below; peak resident memory, least of 3 runs, 569 to 507 MiB,
where the runs of one build differ by up to 50 MiB.

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **The command writes JSON with `Document.AppendJSON`** (core's README,
  JSON) in place of a `json.Encoder`, with the same options (no HTML
  escaping; indented by two spaces for one input that is not an
  archive, one line per document otherwise, and in each file of `-dir`)
  and the same newline after each document. The JSON is appended to one
  buffer, held by the goroutine that writes documents in order, reused
  from one document to the next and let go after a document that leaves
  it larger than 64 MiB: between documents the command keeps at most
  that much, as much as the largest JSON written so far below that. The
  output is the same byte for byte: over the shared corpus (13,727
  files, held-out files run and counted only) and a zip, a tar.gz and a
  zip of archives made of its dev files, as JSON with one input and with
  several, each with spans and without, and as Markdown with one input
  and with several (`-j 2`), standard output, standard error (but for
  the seconds of the last line) and the exit status are those of the
  command before; and with `-dir`, as JSON and as Markdown, over a fifth
  of the dev files and the three archives (2,066 inputs, 2,144 files
  written), the same files with the same bytes. Measured with the
  processor's instruction counter over the whole process (every
  thread), `gofast -j 1 -quiet` over the corpus as JSON with
  `GOMAXPROCS=1`, the code before, the code before with only core
  v0.2.4, and this change in turns, best of 5: 218.83 to 148.71 billion
  instructions (-32.0%): core v0.2.4 alone -0.6%, and `AppendJSON` a
  further -31.6%. Peak resident memory, least of 5 runs: 619.9 to 436.7
  MiB, where the runs of one build differ by up to 80 MiB.

## v0.2.0 (2026-12-02)

Pins go-fast-core v0.2.3 (schema 0.3; was v0.1.31), go-fast-pdf v0.7.0,
go-fast-ooxml v0.8.0, go-fast-msbin v0.3.0, go-fast-odf v0.5.0,
go-fast-rtf v0.5.0, go-fast-html v0.9.1, go-fast-email v0.5.0 and
go-fast-xml v0.7.0. What each library changes is in its changelog; among
them, go-fast-html cuts no JSON or YAML value by size any more (go-fast
is not a text splitter: go-fast-core's README, Series conventions).

- **Breaking: `Extractor.DataBlockBytes` and `-data-block-bytes` are
  removed** (U-1). go-fast-html no longer packs JSON and YAML members
  into blocks of a size; a value is cut along its structure only.
- **XHTML is read as XHTML** (go-fast-html's format `xhtml`): a `.xhtml`
  file, an `application/xhtml+xml` input, or input with no telling name
  that begins with an XML declaration and has an `html` root
  (go-fast-html v0.9.1's `Detect`). A self-closing tag such as
  `<title/>` or `<script/>` closes its element; read as HTML it swallowed
  the rest of the body (a `.xhtml` page with `<title/>` gave no text).
- **An SVG with no XML declaration is read as markup** (U-2), by
  go-fast-html v0.9.0, which takes `<svg` as markup: its text, not its
  tags as plain text. A test now holds it.
- **OpenDocument master templates (`.otm`) and HTML templates (`.oth`)**
  are found in a directory, and the media types
  `application/vnd.oasis.opendocument.text-master-template`, `-text-web`
  and the four flat XML types (`-text-flat-xml`, `-spreadsheet-flat-xml`,
  `-presentation-flat-xml`, `-graphics-flat-xml`) go to go-fast-odf by
  their type (U-6); before, such inputs reached it by their bytes only.
- **README:** objects embedded through OLE (an Office file or a PDF
  wrapped in an OLE object) are no longer listed as not read: go-fast-ooxml,
  go-fast-odf and go-fast-rtf unwrap them with go-fast-core's `oleobject`,
  as go-fast-msbin does (U-4). The command's documentation lists every
  format read (U-7).
- The line on standard error naming a document's warnings of severity
  error is go-fast-core's `Document.Remarks`, as in every go-fast
  command; it is the same.

## v0.1.14

Pins go-fast-core v0.1.31 (after v0.1.17), go-fast-ooxml v0.7.6 (after
v0.7.3), go-fast-msbin v0.2.10 (after v0.2.2), go-fast-xml v0.6.3 (after
v0.5.3), go-fast-pdf v0.6.7 (after v0.6.2), go-fast-html v0.8.5 (after
v0.7.3), go-fast-odf v0.4.6 (after v0.3.1), go-fast-rtf v0.4.2 (after
v0.3.0) and go-fast-email v0.4.2 (after v0.4.0). No routing changes: no
library reads a new format, extension or media type.

- **One text builder for every library,** core's `blocktext`: white
  space, line ends (U+2028 and U+2029 are line ends), spans and display
  regions follow one set of rules. A span covers no white space at its
  ends, except a display region, which covers exactly what is hidden, so
  that taking it out leaves the text as shown.
- **Paragraphs joined into one block** (a note, a comment, a header or
  footer, a table cell) are joined alike by core's `Lines`, and a table
  among them by `Lines.AddTable`: rows on lines, cells parted by tabs.
- **Rules 8 and 9 of core's README, in every library:** a note's or
  cell's text is its own paragraphs and tables; removed text, field
  codes, comments, inner notes and pictures follow it as blocks of their
  own. A footnote, an endnote or a comment follows the block it stands
  in, without cutting it; one in a table cell follows the table; one
  attached to a shape follows the shape's text.
- **Hidden rows of Word tables are declared** (`.docx` and `.doc`), as a
  region of the whole row.
- **Word 6/95 documents** (go-fast-msbin): hidden text declared, text a
  tracked change removed given as notes, and formatting with spans.
- **Excel** (`.xlsx` and `.xls`): a comment or drop-down list on a cell
  of a table follows that table.
- **odf:** endnotes follow their paragraph rather than the end of the
  body, and comments on slides and drawing pages are read (they were left
  out).
- **Warnings name the encoding `UTF-8`** in html, as the other libraries
  do (it said `utf-8`).

## v0.1.13 (2026-11-28)

Pins go-fast-core v0.1.17 (after v0.1.15), go-fast-ooxml v0.7.3 (after
v0.7.1), go-fast-xml v0.5.3 (after v0.5.1), go-fast-pdf v0.6.2 (after
v0.6.0), go-fast-msbin v0.2.2 (after v0.2.1) and go-fast-html v0.7.3
(after v0.7.2). No routing changes.

- **Bytes that are not UTF-8 are checked once, by core's XML scanner,**
  and counted alike. go-fast-ooxml, go-fast-xml and go-fast-pdf report
  them as `text.unmapped_glyphs` ("N byte sequences are not valid UTF-8
  and are read as U+FFFD").
- **Encrypted packages are told by core's `envelope`**, in go-fast-ooxml,
  go-fast-pdf and go-fast-msbin. A rights-managed file known only by an
  `EUL-` licence is now refused as rights-managed.
- **go-fast-html's warning for bytes not valid in the encoding** says
  "are read as U+FFFD" (was "appear as"), in the singular for one.

## v0.1.12 (2026-11-27)

Pins go-fast-pdf v0.6.0 (after v0.5.0), go-fast-ooxml v0.7.1 (after
v0.7.0), go-fast-msbin v0.2.1 (after v0.2.0), go-fast-xml v0.5.1 (after
v0.5.0), go-fast-html v0.7.2 (after v0.7.1) and go-fast-core v0.1.15
(after v0.1.14).

- **XPS and OpenXPS are read, by go-fast-pdf.** By name (`.xps`,
  `.oxps`), by media type (`application/vnd.ms-xpsdocument`,
  `application/oxps`) or by the bytes: a zip archive whose package
  relationships lead to a fixed document sequence (type
  `.../fixedrepresentation`, in either namespace), as go-fast-pdf tells
  them. That test comes before the one for Office, since an XPS document
  has a content-types table as an Office file does; such files went to
  go-fast-ooxml, which refused them. An encrypted XPS document, a
  compound file, goes to go-fast-pdf by its name, which says what
  protects it; it went to go-fast-email, which refused it as an unknown
  compound file.
- **The `&#0;` warning everywhere.** ooxml v0.7.1 and xml v0.5.1 report
  character references to no character as `text.unmapped_glyphs`, as
  html does; xml's `input.repaired` message is as in v0.4.1 again. html
  v0.7.2 says such references "are read as U+FFFD", as ooxml does (xml
  says "appear as" until its next release).
- **Checked against v0.1.11 on the public corpus:** output changes in 14
  of 10,313 dev files and 3 of 3,414 held-out files. In dev, the 11 XPS
  files: 8 are read (the XPS specification, 453 pages, among them), where
  ooxml refused them, and 3 encrypted ones are refused by go-fast-pdf,
  which says what encrypts them; and three XML files whose
  `input.repaired` message is v0.4.1's again. In held-out (counted only),
  the 3 XPS files.

## v0.1.11 (2026-11-27)

Pins go-fast-core v0.1.14 (after v0.1.13) and go-fast-html v0.7.1
(after v0.7.0).

- **Office 2003 XML with a document type declaration goes to
  go-fast-ooxml.** A WordprocessingML 2003 or SpreadsheetML 2003 file, or
  Flat OPC, whose root comes after one document type declaration that
  declares nothing (`<!DOCTYPE Workbook>`, or one naming an external DTD)
  is read by go-fast-ooxml, which reads such files since v0.7.0; it went
  to go-fast-xml. A declaration with an internal subset, or a second one,
  still sends the file to go-fast-xml, since go-fast-ooxml refuses it.
  The scan of a declaration also skips quoted strings now, so a `>`
  or `[` inside an identifier or an entity's value is not taken for its
  end or a subset.
- **html v0.7.1:** a character reference that names no character
  (`&#0;`, a surrogate, a number past U+10FFFF) is counted in a
  `text.unmapped_glyphs` warning of its own.
- **core v0.1.14:** the XML scanner is faster in its default reading,
  which go-fast-ooxml and go-fast-odf use; a VBA project that names UTF-16
  as its code page is read as bytes again.
- **Checked against v0.1.10 on the public corpus:** every output is the
  same, in 10,313 dev files and 3,414 held-out files.

## v0.1.10 (2026-11-27)

Pins go-fast-ooxml v0.7.0 (after v0.6.0), go-fast-msbin v0.2.0 (after
v0.1.5) and go-fast-xml v0.5.0 (after v0.4.1).

- **All the libraries now read with go-fast-core's shared packages.**
  ooxml, msbin and xml dropped their own copies of the XML scanner, the
  character-set decoders, the Office package and compound-file readers
  and the Office helpers, as odf, html, rtf and email did in v0.1.9. Their
  CHANGELOGs have the details. What changes with it:
  - **ooxml:** some warning and error messages are reworded. A compound
    file embedded in a document and damaged is read past the damage and
    listed as unsupported, where it was listed as failed. Names are kept
    to 4 KiB. A SpreadsheetML 2003 file that starts with a document type
    declaration declaring nothing is still sent to go-fast-xml (the
    umbrella sends any such file there), so nothing changes for it here.
  - **msbin:** in Word 6/95 documents, a byte the code page leaves
    undefined in 0x80 to 0x9F is the C1 control (removed as text, counted
    as `text.control_characters_removed`), where it was U+FFFD counted as
    `text.unmapped_glyphs`; a lead byte before an ASCII letter keeps the
    letter; code page 950 decodes the HKSCS pairs. Names are kept to
    4 KiB.
  - **xml:** ISO-2022-JP, `cp936` and `latin9` are read. `&#0;` is
    U+FFFD and counted as a repair, and the `input.repaired` message
    names it.
- **Checked against v0.1.9 on the public corpus:** output changes in 3 of
  10,313 dev files and none of 3,414 held-out files. The three are XML
  (two XLIFF files and a feed) with a `&#0;`, whose `input.repaired`
  message now ends "a character reference to U+0000". The changes in
  Office and legacy Office output that the libraries measured are in
  their own test files, which this corpus does not hold.

## v0.1.9 (2026-11-27)

Pins go-fast-core v0.1.13 (after v0.1.11), go-fast-odf v0.3.1 (after
v0.3.0), go-fast-html v0.7.0 (after v0.6.0), go-fast-rtf v0.3.0 (after
v0.2.1), go-fast-email v0.4.0 (after v0.3.0) and go-fast-pdf v0.5.0
(after v0.4.0).

- **One copy of the shared code.** go-fast-core now holds the readers
  more than one library needs: character sets (`charset`), XML
  (`xmlscan`), Office packages (`opc`), compound files (`cfb`), MIME
  (`rfc822`), HTML character references (`entity`) and the text
  conventions and Office helpers. odf, html, rtf and email use them in
  these releases; ooxml, msbin, xml and pdf follow in theirs. New with
  them: html decodes ISO-2022-JP, email decodes KOI8, the ISO-8859 parts
  and Big5 with HKSCS, GBK byte 0x80 is the euro sign everywhere, and a
  byte a code page leaves undefined in 0x80 to 0x9F is the C1 control
  (removed as text), as the WHATWG Encoding Standard has it.
- **go-fast-pdf v0.5.0:** tables in files without tags, footnotes as
  blocks of kind footnote, paragraphs continued past them (its CHANGELOG
  has the measurements).
- **Checked against main on the public corpus:** output changes in 6 of
  10,313 dev files and 6 of 3,414 held-out files. In dev: three saved web
  pages whose subject, in ISO-2022-JP, is now decoded; a vCard whose value
  ends in a form feed, now a line break; an OpenDocument drawing that is
  refused either way, with its message reworded; a Factur-X invoice whose
  six short lines pdf v0.5.0 reads as paragraphs, not headings. In
  held-out (counted only): three saved web pages, one ics, one msg and
  one XML invoice.

## v0.1.8 (2026-11-27)

Pins go-fast-ooxml v0.6.0 (after v0.5.3).

- **Visio 2013 and later** go to go-fast-ooxml v0.6.0, which reads
  drawings, templates and stencils, with and without macros, under the
  format name `vsdx` (`Source.MIME` tells them apart): by name
  (`.vsdx`, `.vsdm`, `.vstx`, `.vstm`, `.vssx`, `.vssm`, in a directory
  walk too), by their six media types, and by their bytes: a zip with
  `[Content_Types].xml`, as before, or one whose package relationships
  (`_rels/.rels`) name a Visio document, which some programs write
  without `[Content_Types].xml`. The binary `.vsd` and the XML `.vdx`
  of Visio 2003-2010 are not read as Visio.
- **Checked against main on the public corpus:** output changes only
  in the Visio sets, 26 of 10,302 dev files and 12 of 3,411 held-out
  files. Before, 19 dev and 9 held-out Visio files were refused ("no
  Word, Excel or PowerPoint document"), and 7 dev and 3 held-out files
  were opened as zip archives, each member a document of its own (in
  dev: POI's 6 fuzzer cases, whose zip directory is damaged, so that
  detection by bytes cannot look for `[Content_Types].xml`, and a
  libvisio file without one). All 38 are now read as Visio, by their
  name.

## v0.1.7 (2026-11-26)

Pins go-fast-xml v0.4.1 (after v0.2.1) and go-fast-core v0.1.11 (after v0.1.9).

- **go-fast-core v0.1.11** (was v0.1.9). `gofast -stored=` also accepts
  the stored kinds `shape_data` and `linked_data` (core v0.1.10), which
  Visio drawings in go-fast-ooxml will use. Markdown and text join a
  continued paragraph to the one it continues when only footnotes stand
  between them, and write the footnotes after it (core v0.1.11): a
  paragraph cut by a page break, with the notes of the page's foot
  between, is one paragraph again.
  Against core v0.1.10 on the public corpus (13,713 files), the JSON,
  text and Markdown are unchanged: the released go-fast-pdf does not yet
  give footnotes between the pieces.
- **go-fast-xml v0.4.1** (was v0.2.1): 26 built-in profiles (were 13).
  New: electronic invoices (Cross Industry Invoice: Factur-X, ZUGFeRD 2,
  XRechnung; UBL: Peppol), DILA case law with KALI and CNIL, Canadian
  federal laws, translation files (TMX, XLIFF 1.x and 2.x), PubMed
  citations, news agency formats (NewsML-G2, NITF) and procurement
  notices (EU eForms, TED, BOAMP). Children: invoices and XLIFF files
  hand their base64 attachments to the library for their media type,
  NewsML-G2 an item's XHTML body and BOAMP a notice's HTML page to
  go-fast-html.
- **Translation files are routed to go-fast-xml by name**, in a
  directory walk too: `.xlf`, `.xliff`, `.tmx`, and the XLIFF 1.2 of
  Trados, Phrase and memoQ, `.sdlxliff`, `.mxliff`, `.mqxliff`. Not
  `.nitf` or `.ntf`, which binary imagery files also use: NITF stories
  are named `.xml`.
- **Factur-X and ZUGFeRD PDFs:** the invoice a PDF embeds reaches
  go-fast-xml and is read with the `cii` profile. Checked on 4 PDFs of
  the ZUGFeRD corpus (new dev set `pdf-facturx`); before, it was read as
  generic XML.
- **Checked against main (go-fast-xml v0.2.1) on the public corpus:**
  output changes in 4,640 of 10,302 dev files and, by hash, 1,574 of
  3,411 held-out files, all in the XML sets and the four Factur-X PDFs.
  The sets with a new profile change but for files still read
  generically or refused (dev: 18 of 223 invoices, 2 of 524 eForms
  notices, as go-fast-xml reports) and 63 of 1,436 DILA files already
  read with `legifrance`. Akoma Ntoso, CLML and JATS change in 14, 32
  and 1 dev files, where a section number written as its own paragraph
  now takes its own section's attributes (go-fast-xml v0.3.0). No other
  set changes.

## v0.1.6 (2026-11-26)

Pins go-fast-odf v0.3.0 (after v0.2.2).

- **OpenDocument drawings are read** (go-fast-odf v0.3.0): `.odg`, the
  template `.otg` and the flat `.fodg`, and the media types
  `application/vnd.oasis.opendocument.graphics` and `graphics-template`,
  are routed to go-fast-odf, by name in a directory walk too. A drawing
  is one part of kind `page` per page, its shapes in reading order, the
  text of its master page as header or footer. A drawing without a name
  already went to go-fast-odf, which refused it.
- **Old files are read without a false warning** (go-fast-odf v0.3.0): a
  document type declaration that declares nothing, as files of around
  2005 open their manifest and formulas with, is skipped, not refused.
- **Checked against v0.1.5 on the public corpus:** output changes in 66
  of 8,609 dev files: 50 of the 51 `.odg` (the other is a presentation
  saved as `.odg`, read as one before), all 15 `.fodg`, and one `.odt`
  that loses a false `input.stream_damaged`. By hash, 21 of 2,852
  held-out files change: all 16 `.odg` and 4 `.fodg`, and one `.odt`
  that gains an embedded formula. No other output changes.

## v0.1.5 (2026-11-26)

Pins go-fast-html v0.6.0 (after v0.5.0).

- **JSON and YAML are cut along their structure** (go-fast-html v0.6.0):
  blocks of whole values, 1 KiB by default, with their paths and the
  comments around them; a list of records cut across blocks (or at the
  top level) as a table, cells as written; JSON Lines a value a line;
  JSON with comments. `-data-block-bytes` (`Extractor.DataBlockBytes`)
  sets the block size.
- **Markdown front matter** (YAML or TOML) is the first block and fills
  the metadata (title, authors, description, tags, dates, every other key
  in `Extra["front_matter.<key>"]`, nulls kept as written).
- **More names are routed:** `.mdc` (Cursor rules), `.qmd` (Quarto) and
  `.rmd` (R Markdown) as Markdown; `.jsonc` and `.jsonlines` as JSON.
- **Checked against v0.1.4 on the public corpus:** output changes only in
  JSON, JSON Lines, YAML and Markdown with front matter: 178 of their 189
  dev files and 47 of their 51 held-out files (the dev files unchanged
  are one block either way, 385 bytes at most). No other output changes,
  in 8,354 dev files or, by hash, 2,781 held-out files.

## v0.1.4 (2026-11-26)

Pins go-fast-html v0.5.0 (after v0.4.4), go-fast-email v0.3.0 (after
v0.2.1), go-fast-core v0.1.9 (after v0.1.8), go-fast-pdf v0.4.0 (after
v0.3.1), go-fast-ooxml v0.5.3 (after v0.5.2) and go-fast-msbin v0.1.5
(after v0.1.4).

- **Five more formats are routed:**
  - web pages saved as one file (`.mht`, `.mhtml`, `multipart/related`
    saved by a browser), read by go-fast-html as the page with its
    images;
  - subtitles: SubRip (`.srt`) and WebVTT (`.vtt`, `.webvtt`), read by
    go-fast-html, a paragraph per cue with its times;
  - calendars (`.ics`, `.ifb`, `.vcs`, `text/calendar`) and contacts
    (`.vcf`, `.vcard`, `text/vcard`), read by go-fast-email, a heading
    and details for each event or person. A meeting invitation inside an
    email is read as a calendar.
  Files are recognised by name, media type and content (an MHTML header,
  a `BEGIN:VCALENDAR` or `BEGIN:VCARD` first line, the WebVTT signature).
- **PDF (go-fast-pdf v0.4.0):** paragraphs and reading order. A sentence
  is no longer cut where it passes between two copies of one typeface; an
  entry of a table of contents is a paragraph of its own; text in Hebrew
  and Arabic reads in the direction of its paragraph. See go-fast-pdf's
  CHANGELOG.
- Workbooks (go-fast-ooxml, go-fast-msbin through go-fast-core v0.1.9)
  are read about 1 to 2 percent faster; no cell changes.
- **Checked against v0.1.3 on the public corpus:** output changes only in
  the five formats routed now (ics, vcf, mht, srt, vtt): 302 of their 307
  dev files and 108 of their 109 held-out files, read as text before (the
  others are SubRip files of uncertain encoding, refused before and now).
  No other output changes, in 5,227 dev files or, by hash, 1,684 held-out
  files. (The PDF and Office corpora are compared in their libraries.)

## v0.1.3 (2026-11-25)

Pins go-fast-core v0.1.8 (after v0.1.6), go-fast-ooxml v0.5.2 (after
v0.5.0), go-fast-msbin v0.1.4 (after v0.1.3), go-fast-pdf v0.3.1 (after
v0.3.0) and go-fast-xml v0.2.1 (after v0.2.0).

- **Workbooks are read faster.** go-fast-ooxml and go-fast-msbin show a
  sheet's numbers through one engine, go-fast-core's `numfmt`, and
  remember what each format made of a value, so a number repeated on a
  sheet is copied, not worked out again (core's `numfmt.Cache`: 256
  entries a sheet in ooxml, 4,096 in msbin). No cell changes.
- go-fast-pdf v0.3.1 decompresses with go-fast-core's `inflate`; the
  error of a damaged stream in a warning begins `inflate:` where it said
  `zlib:`.
- go-fast-xml v0.2.1 changes only its own command.
- **Checked against v0.1.2 on the public corpus:** no output changes, in
  5,038 dev files or, by hash, 1,633 held-out files.

## v0.1.2 (2026-11-25)

Pins go-fast-xml v0.2.0 (after v0.1.0).

- **Web feeds** (go-fast-xml v0.2.0, after v0.1.0): RSS 0.91 to 2.0,
  RSS 1.0 and Atom 1.0 are read with go-fast-xml's new `feed` profile,
  each item a section with its title as a heading. The HTML an item
  holds (an RSS `description` or `content:encoded`, Atom `type="html"`
  or `"xhtml"`) is handed to the child reader and read by go-fast-html,
  so a feed is one document with an HTML document for each piece of HTML;
  before, that HTML was literal markup in the feed's text. `.rss` and
  `.atom` names now go to go-fast-xml, and a directory stands for them.
- go-fast-xml v0.2.0 also no longer counts, in
  `xml.unmapped_attributes`, the attributes that are in the output as
  notes.
- **Checked against v0.1.1 on the public corpus:** every change is in
  XML. 76 of the 76 dev feeds are read with the `feed` profile and give
  3,280 HTML children; all 3,356 documents pass `Validate`. In 87 other
  dev XML files only the `xml.unmapped_attributes` warning changes (16
  lose it). Held-out files, compared by hash: 64 change, all XML (24
  feeds).

## v0.1.1 (2026-11-24)

Pins go-fast-ooxml v0.5.0 (after v0.4.0) and adds go-fast-msbin v0.1.3;
the other libraries and go-fast-core v0.1.6 are as in v0.1.0.

- **Office documents saved as XML are read by go-fast-ooxml** (v0.5.0,
  after v0.4.0): Flat OPC (`pkg:package`, read as `docx`, `xlsx` or
  `pptx` with `extra.packaging` `flat_opc`), Word 2003's XML document
  (`w:wordDocument`, format `wordml`) and Excel 2003's XML spreadsheet
  (`Workbook`, format `spreadsheetml`). They are known by the root
  element and its namespace within the first 64 KiB, whatever their name
  or media type: before, they went to go-fast-xml, which read them as
  generic XML (deleted revisions as text, pictures as base64, no
  headings or cell formats). XML with a document type declaration stays
  with go-fast-xml. `application/vnd.ms-wordml` and
  `application/vnd.ms-spreadsheetml` go to go-fast-ooxml.
- **Word, Excel and PowerPoint 97-2003 files are read by go-fast-msbin**
  (v0.1.3): `.doc`, `.dot`, `.xls`, `.xlt`, `.xla`, `.ppt`, `.pps`,
  `.pot`, `application/msword`, `application/vnd.ms-excel` and
  `application/vnd.ms-powerpoint`, and any OLE compound file whose
  directory go-fast-msbin's `Detect` names, whatever its name; other
  compound files go to go-fast-email as before. A file named or declared
  as one of these is decided by its bytes: RTF, HTML or XML saved as
  `.doc` or `.xls`, and a zip named `.xls`, are read by the library for
  those bytes. Bytes no library reads go to go-fast-msbin, which names
  what they are. Attachments and embedded objects follow: Word, Excel
  and PowerPoint files attached to messages or embedded in RTF are now
  read. A directory now stands for these files too. Before, they were
  refused ("Office 97-2003 files are not read yet").
- **Checked against go-fast-msbin's corpus** (2,528 files): every file
  `gofastmsbin` reads gives the same document through `gofast`, apart
  from embedded documents, which `gofast` reads more of. Through
  `gofast`, 12 files that `gofastmsbin` refuses are read by their
  bytes: Excel and Word 2003 XML saved as `.xls` and `.doc` (3),
  Graphviz `.dot` files (3), JSON and text named `.doc` (2), `.xlsx` and
  `.docx` files named `.xls` and `.doc` (3), and a zip of XML files
  named `.xls` (1). Held-out files were
  compared by hash and format only. In the public corpus, 3 documents
  change: two messages with an attached `.doc`, and an RTF file with
  embedded Word, Excel and PowerPoint objects. A fourth changes only in
  the wording of the error for an embedded OLE object that is no
  Office file.
- **Checked:** the 42 such files of go-fast-ooxml's soak set give, through
  `gofast`, what `gofastooxml` gives (in one, only the wording of errors
  for embedded Office 97-2003 files, which the umbrella reads itself).
  The 5,036 documents of the public corpus's dev set, and its held-out
  set compared by hash, are unchanged from v0.1.0.

## v0.1.0 (2026-11-24)

The first version: one command and one package for every go-fast format,
and archives.

- **`cmd/gofast`**: reads files, directories and standard input in
  parallel (`-j`), every format of go-fast-pdf, -ooxml, -odf, -rtf, -email,
  -html and -xml, and zip, tar and gzip archives, each archive member a
  document of its own (`data.zip/reports/q3.pdf`), archives inside archives
  down to `-max-depth`. JSON Lines in the order of the inputs and members,
  or one file per document in a tree under `-dir`; Markdown and text;
  core's render flags and limits.
- **XML is read by go-fast-xml** (v0.1.0): `.xml`, `.dita`, `.ditamap`,
  `.docbook` and `.tei` files, `application/xml`, `text/xml` and other
  `+xml` types (not XHTML or SVG), and input that begins with an XML
  declaration, has a document type declaration naming a root other than
  `html`, or whose first element declares a namespace (not XHTML or SVG).
  Its twelve built-in profiles are chosen by the root element. A
  directory now stands for its XML files too. On main before, such files
  were read by go-fast-html as HTML, or left out of a directory; and an
  EPUB's manifest items of an XML type outside its reading order (a page
  map, media overlays) were read as HTML and are now read by go-fast-xml.
  `-charset` is tried for XML whose encoding go-fast-xml does not read.
  `-xml-profile FILE` (`Extractor.XMLProfiles`) adds the caller's
  profiles, tried before the built-in ones and chosen by the root element
  as they are; `-xml-attributes=false` (`Extractor.XMLAttributes`) leaves
  out the attribute notes of generic reading. Forcing one profile on
  every XML file, as `gofastxml -profile` does, is left out: in a batch
  of mixed files it would misread the others.
  Through the umbrella, the 4,587 XML files of the public corpus's dev
  set give the same JSON as `gofastxml`, with and without `-spans`; named
  without an extension, 4,584 are detected as XML by their bytes, and 3
  that have no declaration, document type or namespace are read as HTML.
- **Package `gofast`**: `Detect` (declared media type, extension, bytes),
  `Extractor.Extract` for any input, `Extractor.Child` to read embedded
  documents of any format, `Extractor.Walk` over an archive's members.
- **Bounds on archives**: one member decompressed (1 GiB), all that is
  decompressed from an archive (64 GiB), members held in memory at once
  by all workers (4 GiB), members of an archive read as one document
  (10,000). Overlapping zip members (zip bombs), sparse tar members and
  zip members larger than their compressed size allows are not read;
  member names are cleaned, and `-dir` writes nothing outside its
  directory, with names every system can create.
- **Decompression with go-fast-core's `inflate`**, about twice as fast
  as the standard library: zip members, and `.gz` and `.tar.gz` files of
  up to 1 GiB, which are read into memory and held while they are walked
  (counted under `-max-memory-bytes`); a larger one is read with
  `compress/gzip`. The same output as before; a `.tar.gz` cut short is
  reported as `inflate: the data ends early`, not `unexpected EOF`.
- **A zip cut short is read** by its members' own headers, with
  go-fast-core's `ziprecover` (go-fast-core v0.1.6): the members found are
  read, the one the file ends inside is reported as not read, and the
  archive is reported damaged, with how many members were found. Before,
  such an archive was not read at all. On a zip of 150 ODT files and 150
  messages cut before its directory, the 300 documents are byte-identical
  to the whole archive's.
- **JSON and YAML** (`.json`, `.jsonl`, `.ndjson`, `.geojson`, `.yaml`,
  `.yml`, and their media types) go to go-fast-html, as text; never by
  content.
- **`-charset`** (`Extractor.Charset`): the character set of text that
  declares none and whose set is not certain from its bytes. Given to
  go-fast-email for text in messages, and used for a file go-fast-html
  refuses with `ErrEncodingUnknown`; never before, so it does not override
  a `<meta>`.
- Pins: go-fast-core v0.1.6 (the comparisons below were made with
  v0.1.2), go-fast-pdf v0.3.0, go-fast-ooxml v0.4.0,
  go-fast-odf v0.2.2, go-fast-rtf v0.2.1, go-fast-email v0.2.1,
  go-fast-html v0.4.4, go-fast-xml v0.1.0. Against go-fast-odf v0.2.0, -rtf v0.2.0, -email
  v0.2.0 and -html v0.3.0, over the 22,421 ODF, RTF, email and HTML
  documents of the benchmark set and the 506 the command reads of the
  public corpus, with default flags and with `-cells -spans -images data`,
  36 documents differ, all by go-fast-html v0.4's encodings: 20 pages and
  a KOI8-R message that were read as windows-1252 are decoded (ISO-8859-6,
  EUC-JP, ISO-8859-2 and others); 15 pages declare their encoding past
  the first 1024 bytes, which is now used: 14 keep the same text and lose
  the warning that it was recognised from their bytes, and 1 that declares
  UTF-8 but is written in windows-1252 is read as UTF-8, as a browser
  reads it: an HTML comment has U+FFFD where it had `ï` and `ë`, with
  `text.unmapped_glyphs`. 3 pages refused for their encoding are read.
  go-fast-odf, -rtf and -email give the same output.
  go-fast-ooxml v0.4.0 (after v0.3.0) decompresses with go-fast-core's
  `inflate`, reads a cut file with its `ziprecover`, and fixes three
  readers that kept a view of its scanner: over 8,543 documents (its
  corpus, fixtures and encrypted files, and the 1,980 of its batch
  benchmark), 10 differ with default flags and 14 with `-cells -spans
  -images data`: 4 workbooks keep shared formulas they lost, 2 Word files
  their heading and list styles, and 8 damaged files made by fuzzers or
  for tests give other messages or other recovered blocks.
  Earlier, over the 6,644 documents of the public corpus and
  go-fast-ooxml's, the same files are read as with the earlier pins
  (go-fast-core v0.1.1, -pdf v0.2.1, -odf v0.1.3, -rtf v0.1.2, -email
  v0.1.3, -html v0.2.0); 12 documents differ, by the shared warning codes
  and the warnings now raised where control characters are removed.
  go-fast-pdf v0.3.0 (after v0.2.2) adds `input.decrypted` and
  `text.control_characters_removed`: over the 1,650 PDF files of the
  public corpus, the same files are read, 1,575 documents are the same,
  35 differ only by those warnings, 3 lose U+FFFD from their strings, and
  1 loses the language escapes of its document information.
  go-fast-ooxml v0.2.0 (after v0.1.1) raises the shared codes of core
  v0.1.2 in place of seven of its own and sets `Metadata.Encrypted`: over
  its 6,615 corpus and soak files, the same files are read, 6,513
  documents are the same, and 102 differ only by the code strings, the
  message on damaged document properties and `encrypted: true`.
  go-fast-ooxml v0.3.0 (after v0.2.0) is faster and uses less memory,
  rounds the fifteenth digit of a number as LibreOffice does, reads the
  fonts of a cell's runs, and corrects two warning messages: over the same
  6,615 files, the same files are read, 6,582 documents are the same, 31
  differ by 5,515 numbers in their fifteenth digit, and 2 by the message
  on Excel 4.0 macro sheets.
- Checks: files read from zip, tar and tar.gz archives give the same
  documents as the files read on their own (449 files of every format);
  2,699 corpus files read with no Validate error; tests for detection,
  archives, bounds, order, `-dir` and failures; `FuzzArchive`,
  `FuzzDetect`; CI on Linux, macOS and Windows, Go 1.25 and stable. An
  independent review's findings, in two rounds (among them a hang when a
  memory bound was smaller than nested archives, nested members not
  counted against memory, sparse tar members, a decode budget not
  settled before children) are fixed, with a test for each.
