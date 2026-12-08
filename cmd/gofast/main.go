// Command gofast extracts documents of every format the go-fast libraries
// read (PDF, XPS and OpenXPS; Word, Excel, PowerPoint and Visio, 2007 and
// later and 97-2003; OpenDocument; RTF; email, calendars and contact
// lists; HTML, XHTML, Markdown, text, EPUB, CSV, TSV, Jupyter notebooks,
// JSON, YAML, saved web pages (MHTML) and subtitles; XML of any schema)
// into their shared document model and prints them as JSON, Markdown or plain text. It opens
// zip, tar and gzip archives, and reads many files in parallel.
//
//	gofast [flags] file-or-directory...
//
// A directory stands for the files in it and below it whose extension is
// one of those formats or an archive's (.zip, .tar, .tgz, .gz). A file
// named on the command line is read whatever its name: its format is
// decided by its extension when that is one of those formats (an Office
// 97-2003 extension by the bytes), and otherwise by its bytes. "-" is
// standard input, decided by its bytes alone.
//
// Each file of an archive is a document of its own, named by the archive
// and its path inside it ("data.zip/reports/q3.pdf"); archives inside
// archives are opened too, down to -max-depth. Embedded documents (a PDF
// attached to a message, a workbook in a presentation, a zip attached to a
// message) are read by whichever library reads their format, and come
// with the document that holds them.
//
// With one input that is not an archive the JSON is indented; otherwise
// each document is one line (JSON Lines), in the order of the inputs and
// of the members in each archive, whatever order the workers finish in.
// -dir writes each document to a file of its own instead, in a tree
// that mirrors the inputs. Only documents go to standard output:
// everything said about them goes to standard error, and the exit status
// is 1 if any input or member could not be read.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-fast-docs/go-fast"
	gofastcore "github.com/go-fast-docs/go-fast-core"
	gofastxml "github.com/go-fast-docs/go-fast-xml"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	// After the first interrupt, the next one ends the process at once.
	context.AfterFunc(ctx, stop)
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// config is what the flags set.
type config struct {
	format    string
	output    string
	dir       string
	jobs      int
	quiet     bool
	opts      gofastcore.Options
	render    gofastcore.RenderOptions
	separate  bool // -children=separate
	envelope  bool // -envelope
	extractor *gofast.Extractor
	maxDepth  int
	maxMemory int64
	maxInput  int64 // bytes of standard input or a pipe read into memory
}

// run is the command: it reads args and writes documents to stdout and
// messages to stderr, and returns the exit status.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofast", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var (
		format      = flags.String("format", "json", "what to print: json, markdown or text")
		output      = flags.String("o", "", "write to this file instead of standard output")
		dir         = flags.String("dir", "", "write each document to a file of its own in this directory, in a tree that mirrors the inputs (name.ext.json, .md or .txt)")
		jobs        = flags.Int("j", runtime.NumCPU(), "files read at once")
		images      = flags.String("images", "meta", "images: none, meta (a block for each, with its size and ID) or data (and their bytes)")
		spans       = flags.Bool("spans", false, "record inline styling, links and declared display of ranges of text")
		cells       = flags.Bool("cells", false, "record the cells of spreadsheets with their types and formulas")
		password    = flags.String("password", "", "password passed to the extractor of encrypted files")
		passwordEnv = flags.String("password-env", "", "the name of an environment variable that holds the password, which keeps it off the command line, where other users of the machine can see it")
		charset     = flags.String("charset", "", "the character set (shift_jis, gbk, windows-1250, ...) of text that declares none and whose set is not recognised from its bytes: such text files are refused without it, and text in messages has U+FFFD")
		maxInput    = flags.Int64("max-input-bytes", 0, "bytes of one file or member (0: each library's default; -1: no limit)")
		maxDecoded  = flags.Int64("max-decoded-bytes", 0, "bytes decompressed in one document and the files embedded in it (0: each library's default; -1: no limit)")
		maxText     = flags.Int64("max-text-bytes", 0, "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB; -1: no limit)")
		maxDepth    = flags.Int("max-depth", 0, "how deeply archives inside archives, and embedded documents, are followed (0: the default, 4)")
		maxMember   = flags.Int64("max-member-bytes", 0, "bytes of one archive member decompressed (0: the default, 1 GiB; -1: no limit)")
		maxArchive  = flags.Int64("max-archive-bytes", 0, "bytes decompressed from one archive and the archives in it (0: the default, 64 GiB; -1: no limit)")
		maxMemory   = flags.Int64("max-memory-bytes", 0, "bytes of decompressed archive members held at once by all the workers together (0: the default, 4 GiB); one member larger than it is still read, alone")
		xmlAttrs    = flags.Bool("xml-attributes", true, "in XML read generically (no profile fits), make each attribute a note; -xml-attributes=false leaves them out, for data-style XML")
		envelope    = flags.Bool("envelope", false, "for programs: write a JSON line for each document and each failure, in order, naming the path given: {\"path\":...,\"document\":{...}} (with -format markdown or text, \"markdown\" or \"text\" and a string), {\"path\":...,\"error\":{\"kind\":...,\"message\":...}}, or {\"path\":...,\"skipped\":...} for an archive member not read; messages still go to standard error")
		quiet       = flags.Bool("quiet", false, "say nothing about files that were read; failures are still reported")
		showVersion = flags.Bool("version", false, "print the version and exit")
	)
	var xmlProfiles fileList
	flags.Var(&xmlProfiles, "xml-profile", "a go-fast-xml profile file (JSON, see go-fast-xml's PROFILE_FORMAT.md), tried before the built-in profiles and chosen, as they are, by the root element; may be given more than once")
	renderFlags := gofastcore.AddRenderFlags(flags)
	keys := gofastcore.AddKeyFlag(flags)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gofast [flags] file-or-directory...")
		fmt.Fprintln(stderr, "Extracts files of every go-fast format, and the files in zip, tar and gzip archives. A directory stands for the files in it and below it.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, "gofast", moduleVersion())
		return 0
	}
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "gofast: "+format+"\n", args...)
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	if *format != "json" && *format != "markdown" && *format != "text" {
		return fail("unknown format %q: json, markdown or text", *format)
	}
	if *output != "" && *dir != "" {
		return fail("-o and -dir cannot be used together")
	}
	if *envelope && *dir != "" {
		return fail("-envelope and -dir cannot be used together")
	}
	if *jobs < 1 {
		return fail("-j wants at least 1")
	}
	if *passwordEnv != "" {
		if *password != "" {
			return fail("-password and -password-env cannot be used together")
		}
		v, ok := os.LookupEnv(*passwordEnv)
		if !ok {
			return fail("-password-env: %s is not set", *passwordEnv)
		}
		*password = v
	}
	c := &config{format: *format, output: *output, dir: *dir, jobs: *jobs, quiet: *quiet, envelope: *envelope, maxDepth: *maxDepth,
		maxMemory: *maxMemory, maxInput: *maxInput,
		extractor: &gofast.Extractor{MaxMemberBytes: *maxMember, MaxArchiveBytes: *maxArchive, Charset: *charset}}
	if c.maxMemory == 0 {
		c.maxMemory = 4 << 30
	}
	if !*xmlAttrs {
		c.extractor.XMLAttributes = gofastxml.AttributesNone
	}
	for _, name := range xmlProfiles {
		p, err := loadProfile(name)
		if err != nil {
			return fail("-xml-profile %s: %v", name, err)
		}
		c.extractor.XMLProfiles = append(c.extractor.XMLProfiles, p)
	}
	switch *images {
	case "none":
		c.opts.Images = gofastcore.ImagesNone
	case "meta":
		c.opts.Images = gofastcore.ImagesMeta
	case "data":
		c.opts.Images = gofastcore.ImagesData
	default:
		return fail("unknown value %q for -images: none, meta or data", *images)
	}
	c.opts.Spans, c.opts.Cells, c.opts.Password, c.opts.Keys = *spans, *cells, *password, keys.Keys()
	c.opts.Limits = gofastcore.Limits{MaxInputBytes: *maxInput, MaxDecodedBytes: *maxDecoded, MaxTextBytes: *maxText,
		MaxDepth: *maxDepth}
	c.opts.Child = c.extractor.Child
	if c.jobs > 1 {
		// The files are read in parallel: a library that would also
		// read the pages of one in parallel reads them one at a time.
		c.opts.Workers = 1
	}
	renderFlags.Apply(&c.render)
	c.separate = renderFlags.Separate()

	inputs, status := collect(flags.Args(), stderr, c.envelope)
	if len(inputs) == 0 {
		return max(status, 1)
	}
	if s := c.process(ctx, inputs, stdin, stdout, stderr); s > status {
		status = s
	}
	return status
}

// input is a file to read: named on the command line or found in a
// directory named there.
type input struct {
	path string // as given, or found
	rel  string // its path under -dir: slash-separated
	std  bool   // standard input
	err  error  // with -envelope, what kept the path from being read
}

// collect makes the list of inputs.
func collect(args []string, stderr io.Writer, envelope bool) ([]input, int) {
	var inputs []input
	status := 0
	// With -envelope a path that cannot be read is an input that is its
	// error, so that its line stands in order with the others.
	failed := func(path string, err error) {
		if envelope {
			inputs = append(inputs, input{path: path, err: err})
			return
		}
		fmt.Fprintf(stderr, "gofast: %v\n", err)
		status = 1
	}
	for _, arg := range args {
		if arg == "-" {
			inputs = append(inputs, input{path: "-", rel: "stdin", std: true})
			continue
		}
		info, err := os.Stat(arg)
		if err != nil {
			failed(arg, err)
			continue
		}
		if !info.IsDir() {
			inputs = append(inputs, input{path: arg, rel: filepath.Base(arg)})
			continue
		}
		var found []input
		err = filepath.WalkDir(arg, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if envelope {
					found = append(found, input{path: p, err: err})
					return nil
				}
				fmt.Fprintf(stderr, "gofast: %v\n", err)
				status = 1
				return nil
			}
			// Office keeps a lock file named "~$..." beside an open file.
			if d.Type().IsRegular() && gofast.KnownExtension(d.Name()) && !strings.HasPrefix(d.Name(), "~$") {
				rel, err := filepath.Rel(arg, p)
				if err != nil {
					rel = filepath.Base(p)
				}
				found = append(found, input{path: p, rel: filepath.ToSlash(rel)})
			}
			return nil
		})
		if err != nil {
			failed(arg, err)
		}
		sort.Slice(found, func(i, j int) bool { return found[i].path < found[j].path })
		inputs = append(inputs, found...)
	}
	return inputs, status
}

// task is one document to read, or one thing to report in its place.
type task struct {
	seq     int
	display string // the name messages give it
	name    string // Source.Name
	rel     string // its path under -dir
	kind    gofast.Kind
	r       io.ReaderAt
	size    int64
	done    func() // when the task is finished with r
	err     error  // the task is this error, reported in its place
	note    string // the task is this note, reported in its place
}

// result is a task read.
type result struct {
	task
	doc *gofastcore.Document
	err error
}

// process reads the inputs with c.jobs workers and writes the documents
// in order, and returns the exit status.
func (c *config) process(ctx context.Context, inputs []input, stdin io.Reader, stdout, stderr io.Writer) int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	start := time.Now()

	// One input that is not an archive: its JSON is indented.
	single := len(inputs) == 1 && !inputs[0].std && c.dir == ""
	if single {
		if k, ok := kindOfFile(inputs[0].path); !ok || k.IsArchive() {
			single = false
		}
	}

	window := make(chan struct{}, 4*c.jobs) // tasks between the producer and the writer
	tasks := make(chan task)
	results := make(chan result, c.jobs)
	mem := newMemory(ctx, c.maxMemory)

	go c.produce(ctx, inputs, stdin, tasks, window, mem)

	var wg sync.WaitGroup
	for range c.jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range tasks {
				results <- c.extract(ctx, t)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	w := newWriter(c, stdout, stderr, single)
	defer w.close()
	pending := map[int]result{}
	next := 0
	for r := range results {
		pending[r.seq] = r
		for {
			r, ok := pending[next]
			if !ok {
				break
			}
			delete(pending, next)
			next++
			w.write(r)
			<-window
		}
	}
	if ctx.Err() != nil {
		fmt.Fprintln(stderr, "gofast: interrupted")
		w.status = 1
	}
	if err := w.close(); err != nil {
		fmt.Fprintf(stderr, "gofast: writing: %v\n", err)
		return 1
	}
	if !c.quiet {
		fmt.Fprintf(stderr, "gofast: %d documents, %d not read, in %.1fs\n", w.documents, w.failures, time.Since(start).Seconds())
	}
	return w.status
}

// kindOfFile detects the kind of a file named on the command line.
func kindOfFile(p string) (gofast.Kind, bool) {
	f, err := os.Open(p)
	if err != nil {
		return gofast.Kind{}, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return gofast.Kind{}, false
	}
	return gofast.Detect(p, "", f, st.Size()), true
}

// produce turns the inputs into tasks, in order: a file is one task, an
// archive one task for each of its members.
func (c *config) produce(ctx context.Context, inputs []input, stdin io.Reader, tasks chan<- task, window chan struct{}, mem *memory) {
	defer close(tasks)
	seq := 0
	send := func(t task) bool {
		select {
		case window <- struct{}{}:
		case <-ctx.Done():
			if t.done != nil {
				t.done()
			}
			return false
		}
		t.seq = seq
		seq++
		select {
		case tasks <- t:
			return true
		case <-ctx.Done():
			// The writer waits for every sequence number it was given.
			if t.done != nil {
				t.done()
			}
			t.err, t.r, t.done = ctx.Err(), nil, nil
			tasks <- t
			return false
		}
	}
	for _, in := range inputs {
		if ctx.Err() != nil {
			return
		}
		if in.err != nil {
			if !send(task{display: in.path, err: in.err}) {
				return
			}
			continue
		}
		r, size, closeFn, err := open(in, stdin, c.maxInput)
		if err != nil {
			if !send(task{display: in.path, err: err}) {
				return
			}
			continue
		}
		k := gofast.Detect(in.path, "", r, size)
		if in.std {
			k = gofast.Detect("", "", r, size)
		}
		name := filepath.Base(in.path)
		if !k.IsArchive() {
			if !send(task{display: in.path, name: name, rel: in.rel, kind: k, r: r, size: size, done: closeFn}) {
				return
			}
			continue
		}
		// The archive's file stays open until its last member is read.
		refs := &refCount{close: closeFn}
		refs.add()
		err = c.extractor.Walk(ctx, k, in.path, r, size, gofast.WalkOptions{MaxDepth: c.maxDepth, Hold: mem.hold},
			func(m gofast.Member) error {
				refs.add()
				release := m.Release
				ok := send(task{display: in.path + "/" + m.Path, name: name + "/" + m.Path, rel: in.rel + "/" + m.Path,
					kind: gofast.Detect(m.Path, "", m.R, m.Size), r: m.R, size: m.Size, done: func() {
						if release != nil {
							release()
						}
						refs.done()
					}})
				if !ok {
					return ctx.Err()
				}
				return nil
			},
			func(s gofast.Skipped) {
				t := task{display: in.path + "/" + s.Path, err: errors.New("not read: " + s.Reason)}
				if s.Note {
					t.err, t.note = nil, s.Reason
				}
				send(t)
			})
		refs.done()
		if err != nil && ctx.Err() == nil {
			if !send(task{display: in.path, err: err}) {
				return
			}
		}
	}
}

// open opens an input for reading at any offset: a regular file in
// place; standard input, a pipe or a device read into memory, up to
// maxInput bytes (0: 1 GiB; negative: no bound).
func open(in input, stdin io.Reader, maxInput int64) (io.ReaderAt, int64, func(), error) {
	limit := maxInput
	switch {
	case limit == 0:
		limit = 1 << 30
	case limit < 0:
		limit = math.MaxInt64 - 1
	}
	readAll := func(r io.Reader) (io.ReaderAt, int64, func(), error) {
		b, err := io.ReadAll(io.LimitReader(r, limit+1))
		if err != nil {
			return nil, 0, nil, err
		}
		if int64(len(b)) > limit {
			return nil, 0, nil, fmt.Errorf("larger than %d bytes, the bound on input read into memory (-max-input-bytes)", limit)
		}
		return bytesAt(b), int64(len(b)), func() {}, nil
	}
	if in.std {
		return readAll(stdin)
	}
	f, err := os.Open(in.path)
	if err != nil {
		return nil, 0, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, nil, err
	}
	if !st.Mode().IsRegular() {
		defer f.Close()
		return readAll(f)
	}
	return f, st.Size(), func() { f.Close() }, nil
}

// extract reads one task.
func (c *config) extract(ctx context.Context, t task) (res result) {
	res.task = t
	if t.done != nil {
		defer t.done()
	}
	if t.err != nil || t.note != "" {
		return res
	}
	defer func() {
		// A library that panics on an input fails that input, not the
		// run.
		if p := recover(); p != nil {
			res.doc, res.err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	o := c.opts
	o.Name = t.name
	res.doc, res.err = c.extractor.ExtractKind(ctx, t.kind, "", t.r, t.size, &o)
	return res
}

// refCount closes an archive's file when its members are all read.
type refCount struct {
	n     atomic.Int64
	close func()
}

func (r *refCount) add() { r.n.Add(1) }
func (r *refCount) done() {
	if r.n.Add(-1) == 0 && r.close != nil {
		r.close()
	}
}

// memory bounds the bytes of decompressed members held at once.
type memory struct {
	ctx  context.Context
	mu   sync.Mutex
	cond *sync.Cond
	used int64
	cap  int64
}

func newMemory(ctx context.Context, limit int64) *memory {
	m := &memory{ctx: ctx, cap: limit}
	m.cond = sync.NewCond(&m.mu)
	// A cancelled run wakes whoever waits.
	context.AfterFunc(ctx, func() {
		m.mu.Lock()
		m.cond.Broadcast()
		m.mu.Unlock()
	})
	return m
}

// hold waits until n bytes fit beside what others hold (own is what the
// caller itself holds, which it cannot give back while it waits), takes
// them, and returns the function that gives them back. More than the
// bound is taken when nothing else is held, so a large member is read
// alone. It gives up when the run is cancelled.
func (m *memory) hold(n, own int64) (func(), error) {
	if m.cap < 0 {
		return func() {}, nil
	}
	m.mu.Lock()
	for m.used-own > 0 && m.used > m.cap-min(n, m.cap) && m.ctx.Err() == nil {
		m.cond.Wait()
	}
	if err := m.ctx.Err(); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	m.used += n
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			m.used -= n
			m.cond.Broadcast()
			m.mu.Unlock()
		})
	}, nil
}

// writer writes documents in order.
type writer struct {
	c         *config
	stderr    io.Writer
	out       *bufio.Writer
	file      *os.File
	single    bool
	written   int
	documents int
	failures  int
	status    int
	paths     map[string]bool // files written under -dir
	closed    bool
	err       error
	jsonOpts  *gofastcore.JSONOptions // indented for one input, else (or with -children=separate) one line per document
	buf       []byte                  // the JSON of a document; see jsonBufferLimit
}

func newWriter(c *config, stdout, stderr io.Writer, single bool) *writer {
	w := &writer{c: c, stderr: stderr, single: single, paths: map[string]bool{}}
	if single && !c.separate && !c.envelope {
		w.jsonOpts = &gofastcore.JSONOptions{Indent: "  "}
	}
	switch {
	case c.dir != "":
	case c.output != "":
		f, err := os.Create(c.output)
		if err != nil {
			w.err = err
			return w
		}
		w.file, w.out = f, bufio.NewWriter(f)
	default:
		w.out = bufio.NewWriter(stdout)
	}
	return w
}

// write writes one result: a document, or what went wrong with it.
func (w *writer) write(r result) {
	if r.err == nil && r.task.err != nil {
		r.err = r.task.err
	}
	if r.note != "" {
		if !w.c.quiet {
			fmt.Fprintf(w.stderr, "%s: %s\n", r.display, r.note)
		}
		if w.c.envelope && w.err == nil {
			w.err = w.envelopeLine(r.display, "skipped", func(b []byte) []byte {
				return gofastcore.AppendJSONString(b, r.note, nil)
			})
		}
		return
	}
	if r.err != nil {
		if !errors.Is(r.err, context.Canceled) {
			fmt.Fprintf(w.stderr, "%s: %v\n", r.display, r.err)
			if w.c.envelope && w.err == nil {
				w.err = w.envelopeLine(r.display, "error", func(b []byte) []byte {
					b = append(b, `{"kind":`...)
					b = gofastcore.AppendJSONString(b, errorKind(r.err), nil)
					b = append(b, `,"message":`...)
					b = gofastcore.AppendJSONString(b, r.err.Error(), nil)
					return append(b, '}')
				})
			}
		}
		w.failures++
		w.status = 1
		return
	}
	if w.err != nil {
		return
	}
	w.documents++
	if !w.c.quiet {
		if note := r.doc.Remarks(); note != "" {
			fmt.Fprintf(w.stderr, "%s: %s\n", r.display, note)
		}
	}
	if w.c.dir != "" {
		if err := w.writeFile(r); err != nil {
			fmt.Fprintf(w.stderr, "%s: %v\n", r.display, err)
			w.status = 1
		}
		return
	}
	if err := w.render(w.out, r, true); err != nil {
		w.err = err
	}
	w.written++
}

// render writes a document in the chosen format; between says whether to
// separate it from the documents before it in one stream. With
// -children=separate its embedded documents, at any depth, follow it as
// documents of their own, each traced to its place (Source.Origin): a
// JSON line each, and in text and Markdown after a blank line, the first
// line naming the child and its parent.
func (w *writer) render(out io.Writer, r result, between bool) error {
	if w.c.envelope {
		docs := []*gofastcore.Document{r.doc}
		if w.c.separate {
			docs = r.doc.Separate()
		}
		for _, d := range docs {
			if err := w.envelopeDocument(r.display, d); err != nil {
				return err
			}
		}
		return nil
	}
	if !w.c.separate {
		return w.renderOne(out, r.doc, r.display, between)
	}
	for i, d := range r.doc.Separate() {
		if i > 0 && w.c.format != "json" {
			if _, err := fmt.Fprintln(out); err != nil {
				return err
			}
		}
		if err := w.renderOne(out, d, r.display, between && i == 0); err != nil {
			return err
		}
	}
	return nil
}

// renderOne writes one document; between says whether to separate it,
// under its display name, from the documents before it in one stream.
func (w *writer) renderOne(out io.Writer, doc *gofastcore.Document, display string, between bool) error {
	switch w.c.format {
	case "json":
		var err error
		w.buf, err = doc.AppendJSON(w.buf[:0], w.jsonOpts)
		if err == nil {
			w.buf = append(w.buf, '\n')
			_, err = out.Write(w.buf)
		}
		if cap(w.buf) > jsonBufferLimit {
			w.buf = nil
		}
		return err
	case "markdown":
		if between && !w.single {
			if w.written > 0 {
				fmt.Fprintln(out)
			}
			fmt.Fprintf(out, "<!-- %s -->\n\n", strings.ReplaceAll(display, "--", "- -"))
		}
		if err := doc.WriteMarkdown(out, &w.c.render); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out)
		return err
	default:
		if between && !w.single {
			if w.written > 0 {
				fmt.Fprintln(out)
			}
			fmt.Fprintf(out, "==> %s <==\n", display)
		}
		if err := doc.WriteText(out, &w.c.render); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out)
		return err
	}
}

// envelopeDocument writes doc as one line of -envelope: under
// "document" its JSON, or under "markdown" or "text" its rendering as a
// string.
func (w *writer) envelopeDocument(path string, doc *gofastcore.Document) error {
	if w.c.format == "json" {
		return w.envelopeLine(path, "document", func(b []byte) []byte {
			b, err := doc.AppendJSON(b, nil)
			if err != nil {
				w.err = err
			}
			return b
		})
	}
	var sb strings.Builder
	var err error
	if w.c.format == "markdown" {
		err = doc.WriteMarkdown(&sb, &w.c.render)
	} else {
		err = doc.WriteText(&sb, &w.c.render)
	}
	if err != nil {
		return err
	}
	return w.envelopeLine(path, w.c.format, func(b []byte) []byte {
		return gofastcore.AppendJSONString(b, sb.String(), nil)
	})
}

// envelopeLine writes {"path":path,"key":value} and a line end, value
// appended by add, to the output.
func (w *writer) envelopeLine(path, key string, add func([]byte) []byte) error {
	if w.out == nil {
		return nil
	}
	b := append(w.buf[:0], `{"path":`...)
	b = gofastcore.AppendJSONString(b, path, nil)
	b = append(b, ',', '"')
	b = append(b, key...)
	b = append(b, '"', ':')
	b = add(b)
	b = append(b, '}', '\n')
	_, err := w.out.Write(b)
	w.buf = b
	if cap(w.buf) > jsonBufferLimit {
		w.buf = nil
	}
	return err
}

// errorKind names what went wrong in an -envelope error, from the errors
// every library returns (go-fast-core's Err values), "not_found" for a
// path that does not exist, and "failed" for any other, such as a file
// that cannot be opened.
func errorKind(err error) string {
	switch {
	case errors.Is(err, gofastcore.ErrPasswordRequired):
		return "password_required"
	case errors.Is(err, gofastcore.ErrWrongPassword):
		return "wrong_password"
	case errors.Is(err, gofastcore.ErrKeyRequired):
		return "key_required"
	case errors.Is(err, gofastcore.ErrLimitExceeded):
		return "limit_exceeded"
	case errors.Is(err, gofastcore.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, gofastcore.ErrMalformed):
		return "malformed"
	case errors.Is(err, fs.ErrNotExist):
		return "not_found"
	}
	return "failed"
}

// jsonBufferLimit is the largest JSON buffer kept from one document to
// the next. Each goroutine that writes JSON appends a document's JSON to a
// buffer of its own, reused for every document it writes; a buffer larger
// than this after a document is dropped, so that one huge document does
// not hold its memory for the rest of the run.
const jsonBufferLimit = 64 << 20 // 64 MiB

var extensions = map[string]string{"json": ".json", "markdown": ".md", "text": ".txt"}

// writeFile writes a document to its file under -dir.
func (w *writer) writeFile(r result) error {
	p, err := outputPath(w.c.dir, r.rel, extensions[w.c.format])
	if err != nil {
		return err
	}
	// Names that differ only in case are one file on Windows and macOS:
	// there, the second gets a number.
	for i := 2; w.paths[pathKey(p)]; i++ {
		q := strings.TrimSuffix(p, extensions[w.c.format]) + fmt.Sprintf("~%d", i) + extensions[w.c.format]
		if !w.paths[pathKey(q)] {
			fmt.Fprintf(w.stderr, "%s: written to %s, as another document's file has the same name but for case\n", r.display, q)
			p = q
			break
		}
	}
	w.paths[pathKey(p)] = true
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	bw := bufio.NewWriter(f)
	err = w.render(bw, r, false)
	if e := bw.Flush(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

// outputPath is the file a document whose path under -dir is rel is
// written to: inside dir whatever rel says, with names every system can
// create (no characters Windows forbids, no trailing dot or space, no
// device name such as CON or NUL).
func outputPath(dir, rel, ext string) (string, error) {
	var parts []string
	for _, el := range strings.Split(filepath.ToSlash(rel), "/") {
		switch el {
		case "", ".":
			continue
		case "..":
			el = "_"
		}
		el = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"\|?*`, r) {
				return '_'
			}
			return r
		}, el)
		if t := strings.TrimRight(el, ". "); t != el {
			el = t + "_"
		}
		if reserved(el) {
			el = "_" + el
		}
		parts = append(parts, el)
	}
	if len(parts) == 0 {
		parts = []string{"document"}
	}
	p := filepath.Join(append([]string{dir}, parts...)...) + ext
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	absP, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if r, err := filepath.Rel(absDir, absP); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside %s", path.Clean(rel), dir)
	}
	return p, nil
}

// pathKey is what makes two output files one: their names, without
// case where the file system ignores it.
func pathKey(p string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(p)
	}
	return p
}

// reserved reports whether a name is a Windows device name, with or
// without an extension.
func reserved(name string) bool {
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9'
}

// close flushes and closes the output; it may be called more than once.
func (w *writer) close() error {
	if w.closed {
		return w.err
	}
	w.closed = true
	if w.out != nil {
		if err := w.out.Flush(); err != nil && w.err == nil {
			w.err = err
		}
	}
	if w.file != nil {
		if err := w.file.Close(); err != nil && w.err == nil {
			w.err = err
		}
	}
	return w.err
}

// bytesAt reads from a byte slice.
type bytesAt []byte

func (b bytesAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("negative offset")
	}
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// moduleVersion is the version this command was built from.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// fileList is a flag that may be given more than once.
type fileList []string

func (f *fileList) String() string { return strings.Join(*f, ",") }

func (f *fileList) Set(v string) error {
	*f = append(*f, v)
	return nil
}

// loadProfile reads a go-fast-xml profile file.
func loadProfile(name string) (*gofastxml.Profile, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return gofastxml.LoadProfile(f)
}
