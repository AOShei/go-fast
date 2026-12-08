// Command corpusdiff compares what two builds of gofast give for every
// file of the public test corpus, before a release: the last release,
// installed from the module proxy, and the code in this directory.
//
//	go run ./internal/corpusdiff -base v0.6.6
//
// Each file is read by both builds in JSON and in Markdown (and in JSON
// with -spans, with -spans), and what each wrote, its exit status and its
// messages are compared. The report counts, for each set and each folder
// of the corpus, the files that gave something else. Files of the
// development set that changed are named; with -out, what each build gave
// for them is written there, to be read side by side. Files of the
// held-out set are counted only: they are scored, never inspected, so
// none is named and nothing they give is kept.
//
// The head build is made with the environment's GOWORK, so that a
// workspace can bring in libraries not yet released. The exit status is 0
// when nothing changed, 1 when something did, and 2 on an error.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

func main() {
	base := flag.String("base", "", "the release to compare with, such as v0.6.6 (required unless -base-bin is given)")
	baseBin := flag.String("base-bin", "", "a gofast binary to use as the base instead of installing -base")
	headBin := flag.String("head-bin", "", "a gofast binary to use as the head instead of building this directory")
	corpus := flag.String("corpus", "", "the corpus, holding dev and heldout (default: $GOFAST_CORPUS, else ../.testdata/corpus)")
	jobs := flag.Int("j", 4, "files read at once; each run of gofast has two threads")
	spans := flag.Bool("spans", false, "also compare the JSON given with -spans")
	out := flag.String("out", "", "write what each build gave for the development files that changed to this directory")
	timeout := flag.Duration("timeout", 10*time.Minute, "the longest one run of gofast may take")
	memory := flag.String("memory", "3GiB", "GOMEMLIMIT of each run of gofast")
	list := flag.Int("list", 20, "development files named for each folder and form; -1 for all")
	flag.Parse()
	if flag.NArg() > 0 || *base == "" && *baseBin == "" || *jobs < 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(config{
		base: *base, baseBin: *baseBin, headBin: *headBin, corpus: *corpus,
		jobs: *jobs, spans: *spans, out: *out, timeout: *timeout, memory: *memory, list: *list,
	}); err != nil {
		if errors.Is(err, errChanged) {
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "corpusdiff:", err)
		os.Exit(2)
	}
}

type config struct {
	base, baseBin, headBin, corpus string
	jobs                           int
	spans                          bool
	out                            string
	timeout                        time.Duration
	memory                         string
	list                           int
}

var errChanged = errors.New("output changed")

// A form is one way of running gofast on a file.
type form struct {
	name string
	args []string
}

// A file of the corpus: its set (dev or heldout), its folder and its path
// under the set.
type file struct {
	set, folder, rel, path string
}

// What one build gave for a file in one form: the SHA-256 of what it
// wrote, its messages (the first MiB of them), and its exit status.
type output struct {
	sum      [sha256.Size]byte
	stderr   []byte
	status   int
	timedOut bool
}

// key counts the files of a set and folder that gave something else in
// a form.
type key struct{ set, form, folder string }

func run(c config) error {
	if c.corpus == "" {
		c.corpus = cmp.Or(os.Getenv("GOFAST_CORPUS"), filepath.Join("..", ".testdata", "corpus"))
	}
	files, err := walk(c.corpus)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "corpusdiff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	baseBin, headBin, err := builds(c, tmp)
	if err != nil {
		return err
	}
	forms := []form{{"json", []string{"-format", "json"}}, {"markdown", []string{"-format", "markdown"}}}
	if c.spans {
		forms = append(forms, form{"json-spans", []string{"-format", "json", "-spans"}})
	}
	env := append(os.Environ(), "GOMAXPROCS=2", "GOMEMLIMIT="+c.memory)

	var (
		mu      sync.Mutex
		counted = map[[2]string]int{} // set, folder: files
		changed = map[key]int{}
		status  = map[key]int{} // exit status changed
		timeout = map[key]int{} // a run took too long
		named   = map[key][]string{}
		failed  error
		wg      sync.WaitGroup
		work    = make(chan file)
	)
	start := time.Now()
	for range c.jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range work {
				for _, fm := range forms {
					a := gofast(baseBin, fm.args, f.path, env, c.timeout, nil)
					b := gofast(headBin, fm.args, f.path, env, c.timeout, nil)
					same := a.status == b.status && !a.timedOut && !b.timedOut &&
						a.sum == b.sum && bytes.Equal(a.stderr, b.stderr)
					k := key{f.set, fm.name, f.folder}
					mu.Lock()
					if a.timedOut || b.timedOut {
						timeout[k]++
					}
					if !same {
						changed[k]++
						if a.status != b.status {
							status[k]++
						}
						if f.set == "dev" {
							named[k] = append(named[k], f.rel)
						}
					}
					mu.Unlock()
					if !same && f.set == "dev" && c.out != "" {
						if err := keep(c.out, fm, f, baseBin, headBin, env, c.timeout); err != nil {
							mu.Lock()
							failed = cmp.Or(failed, err)
							mu.Unlock()
						}
					}
				}
				mu.Lock()
				counted[[2]string{f.set, f.folder}]++
				mu.Unlock()
			}
		}()
	}
	for _, f := range files {
		work <- f
	}
	close(work)
	wg.Wait()
	if failed != nil {
		return failed
	}
	report(os.Stdout, c, forms, counted, changed, status, timeout, named, time.Since(start))
	if len(changed) > 0 {
		return errChanged
	}
	return nil
}

// walk lists the files of the corpus's two sets, in a fixed order.
func walk(corpus string) ([]file, error) {
	var files []file
	for _, set := range []string{"dev", "heldout"} {
		root := filepath.Join(corpus, set)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			folder, _, ok := strings.Cut(filepath.ToSlash(rel), "/")
			if !ok {
				folder = "."
			}
			files = append(files, file{set, folder, filepath.ToSlash(rel), path})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("the corpus: %w", err)
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no files in %s/dev or %s/heldout", corpus, corpus)
	}
	return files, nil
}

// builds returns the two binaries: the base installed from the module
// proxy, and the head built from this directory, unless given.
func builds(c config, tmp string) (base, head string, err error) {
	base, head = c.baseBin, c.headBin
	if base == "" {
		dir := filepath.Join(tmp, "base")
		cmd := exec.Command("go", "install", "github.com/go-fast-docs/go-fast/cmd/gofast@"+c.base)
		cmd.Env = append(os.Environ(), "GOBIN="+dir, "GOWORK=off", "GOFLAGS=")
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			return "", "", fmt.Errorf("installing gofast %s: %w", c.base, err)
		}
		base = filepath.Join(dir, "gofast"+exe())
	}
	if head == "" {
		head = filepath.Join(tmp, "head", "gofast"+exe())
		cmd := exec.Command("go", "build", "-o", head, "./cmd/gofast")
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			return "", "", fmt.Errorf("building gofast here: %w", err)
		}
	}
	return base, head, nil
}

func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// gofast runs bin on one file, one at a time, with its messages about
// files read kept quiet. What it writes goes to w as well, if w is not
// nil.
func gofast(bin string, args []string, path string, env []string, timeout time.Duration, w io.Writer) output {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append(append([]string{"-j", "1", "-quiet"}, args...), path)...)
	cmd.Env = env
	cmd.WaitDelay = 5 * time.Second
	h := sha256.New()
	stderr := &capped{left: 1 << 20}
	cmd.Stdout, cmd.Stderr = h, stderr
	if w != nil {
		cmd.Stdout = io.MultiWriter(h, w)
	}
	err := cmd.Run()
	o := output{stderr: stderr.b}
	h.Sum(o.sum[:0])
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		o.timedOut, o.status = true, -1
	case errors.As(err, &exit):
		o.status = exit.ExitCode()
	case err != nil:
		o.status, o.stderr = -2, []byte(err.Error())
	}
	return o
}

// capped keeps the first bytes written to it, up to left, and drops
// the rest.
type capped struct {
	b    []byte
	left int
}

func (c *capped) Write(p []byte) (int, error) {
	n := min(len(p), c.left)
	c.b, c.left = append(c.b, p[:n]...), c.left-n
	return len(p), nil
}

// keep runs both builds again on a development file that changed, and
// writes what each gave under dir: base/form/path.out and
// head/form/path.out, with the exit status and messages at the end of
// each where there are any.
func keep(dir string, fm form, f file, baseBin, headBin string, env []string, timeout time.Duration) error {
	for _, side := range []struct{ name, bin string }{{"base", baseBin}, {"head", headBin}} {
		path := filepath.Join(dir, side.name, fm.name, filepath.FromSlash(f.rel)) + ".out"
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		w, err := os.Create(path)
		if err != nil {
			return err
		}
		o := gofast(side.bin, fm.args, f.path, env, timeout, w)
		if len(o.stderr) > 0 || o.status != 0 {
			fmt.Fprintf(w, "\n--- exit status %d, timed out %v; messages:\n%s", o.status, o.timedOut, o.stderr)
		}
		if err := w.Close(); err != nil {
			return err
		}
	}
	return nil
}

func report(w *os.File, c config, forms []form, files map[[2]string]int, changed, status, timeout map[key]int, named map[key][]string, took time.Duration) {
	base := cmp.Or(c.base, c.baseBin)
	fmt.Fprintf(w, "corpusdiff: %s against %s, %s\n", base, cmp.Or(c.headBin, "this directory"), took.Round(time.Second))
	for _, set := range []string{"dev", "heldout"} {
		total := 0
		var folders []string
		for k, n := range files {
			if k[0] == set {
				total += n
				folders = append(folders, k[1])
			}
		}
		slices.Sort(folders)
		fmt.Fprintf(w, "\n%s: %d files\n", set, total)
		for _, fm := range forms {
			sum, st, to := 0, 0, 0
			for _, folder := range folders {
				k := key{set, fm.name, folder}
				sum, st, to = sum+changed[k], st+status[k], to+timeout[k]
			}
			fmt.Fprintf(w, "  %-10s changed %d (exit status changed %d, timed out %d)\n", fm.name, sum, st, to)
			for _, folder := range folders {
				k := key{set, fm.name, folder}
				if changed[k] == 0 && timeout[k] == 0 {
					continue
				}
				fmt.Fprintf(w, "    %-16s %d of %d (exit status changed %d, timed out %d)\n", folder, changed[k], files[[2]string{set, folder}], status[k], timeout[k])
				names := named[k]
				slices.Sort(names)
				if c.list >= 0 && len(names) > c.list {
					names = append(names[:c.list:c.list], fmt.Sprintf("and %d more", len(names)-c.list))
				}
				for _, n := range names {
					fmt.Fprintf(w, "      %s\n", n)
				}
			}
		}
	}
	if c.out != "" && len(named) > 0 {
		fmt.Fprintf(w, "\nWhat changed in the development set is in %s (base and head).\n", c.out)
	}
}
