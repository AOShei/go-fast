package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// envelope is one line of -envelope.
type envelope struct {
	Path     string               `json:"path"`
	Document *gofastcore.Document `json:"document"`
	Markdown *string              `json:"markdown"`
	Text     *string              `json:"text"`
	Error    *struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
	} `json:"error"`
	Skipped *string `json:"skipped"`
}

func envelopes(t *testing.T, out string) []envelope {
	t.Helper()
	var es []envelope
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		var e envelope
		d := json.NewDecoder(strings.NewReader(line))
		d.DisallowUnknownFields()
		if err := d.Decode(&e); err != nil {
			t.Fatalf("%v: %q", err, line)
		}
		es = append(es, e)
	}
	return es
}

// -envelope gives every input a line, in the order of the inputs, naming
// the path as given: a document, the error that kept a file from being
// read (a missing file, a damaged one), and an archive's members under
// the archive's path.
func TestEnvelope(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.md")
	os.WriteFile(good, []byte("# Good"), 0o644)
	bad := filepath.Join(dir, "bad.docx")
	os.WriteFile(bad, []byte("not a zip"), 0o644)
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0o755)
	os.WriteFile(filepath.Join(sub, "good.md"), []byte("Other"), 0o644)
	zipPath := filepath.Join(dir, "a.zip")
	writeZip(t, zipPath, [2]string{"x.txt", "In the zip."})
	missing := filepath.Join(dir, "missing.pdf")

	out, errs, status := runCmd(t, "", "-envelope", "-quiet", good, bad, missing, sub, zipPath)
	if status != 1 {
		t.Fatalf("status %d: %s", status, errs)
	}
	es := envelopes(t, out)
	want := []string{good, bad, missing, filepath.Join(sub, "good.md"), zipPath + "/x.txt"}
	if len(es) != len(want) {
		t.Fatalf("%d lines, want %d:\n%s", len(es), len(want), out)
	}
	for i, e := range es {
		if e.Path != want[i] {
			t.Errorf("line %d: path %q, want %q", i, e.Path, want[i])
		}
	}
	if d := es[0].Document; d == nil || d.Parts[0].Blocks[0].Text != "Good" {
		t.Errorf("good: %+v", es[0])
	}
	if e := es[1].Error; e == nil || e.Kind != "malformed" && e.Kind != "unsupported" || e.Message == "" || es[1].Document != nil {
		t.Errorf("bad: %+v", es[1])
	}
	if e := es[2].Error; e == nil || e.Kind != "not_found" {
		t.Errorf("missing: %+v", es[2])
	}
	if d := es[4].Document; d == nil || d.Parts[0].Blocks[0].Text != "In the zip." {
		t.Errorf("zip member: %+v", es[4])
	}
	// Messages still go to standard error.
	if !strings.Contains(errs, "bad.docx: ") {
		t.Errorf("stderr: %q", errs)
	}

	// One input: one line, not indented JSON.
	out, _, status = runCmd(t, "", "-envelope", "-quiet", good)
	if es := envelopes(t, out); status != 0 || len(es) != 1 || strings.Count(out, "\n") != 1 || es[0].Document == nil {
		t.Errorf("one input: %d %q", status, out)
	}
	// Standard input is "-".
	out, _, status = runCmd(t, "Hello from stdin.", "-envelope", "-quiet", "-")
	if es := envelopes(t, out); status != 0 || len(es) != 1 || es[0].Path != "-" || es[0].Document == nil {
		t.Errorf("stdin: %d %q", status, out)
	}
	// Markdown and text are strings.
	out, _, _ = runCmd(t, "", "-envelope", "-quiet", "-format", "markdown", good)
	if es := envelopes(t, out); len(es) != 1 || es[0].Markdown == nil || *es[0].Markdown != "# Good\n" {
		t.Errorf("markdown: %q", out)
	}
	out, _, _ = runCmd(t, "", "-envelope", "-quiet", "-format", "text", good)
	if es := envelopes(t, out); len(es) != 1 || es[0].Text == nil || !strings.Contains(*es[0].Text, "Good") {
		t.Errorf("text: %q", out)
	}
	// Not with -dir.
	if _, _, status := runCmd(t, "", "-envelope", "-dir", filepath.Join(dir, "o"), good); status != 2 {
		t.Errorf("-envelope -dir: status %d", status)
	}
}

// With -children=separate, each embedded document is a line of its own
// under its parent's path.
func TestEnvelopeSeparate(t *testing.T) {
	dir := t.TempDir()
	msg := "From: a@example.org\r\nSubject: Outer\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=b\r\n\r\n" +
		"--b\r\nContent-Type: text/plain\r\n\r\nOuter body.\r\n" +
		"--b\r\nContent-Type: message/rfc822\r\nContent-Disposition: attachment; filename=inner.eml\r\n\r\n" +
		"From: b@example.org\r\nSubject: Inner\r\n\r\nInner body.\r\n" +
		"--b--\r\n"
	p := filepath.Join(dir, "outer.eml")
	os.WriteFile(p, []byte(msg), 0o644)
	out, errs, status := runCmd(t, "", "-envelope", "-quiet", "-children=separate", p)
	es := envelopes(t, out)
	if status != 0 || len(es) != 2 || es[0].Path != p || es[1].Path != p || es[1].Document == nil ||
		es[1].Document.Source.Origin == nil || es[1].Document.Source.Origin.Path != "1" {
		t.Errorf("status %d %s\n%s", status, errs, out)
	}
}

// -password-env reads the password from the environment; it cannot be
// given with -password, and its variable must be set.
func TestPasswordEnv(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.md")
	os.WriteFile(good, []byte("# Good"), 0o644)
	t.Setenv("GOFAST_TEST_PASSWORD", "secret")
	if _, errs, status := runCmd(t, "", "-quiet", "-password-env", "GOFAST_TEST_PASSWORD", good); status != 0 {
		t.Errorf("set: status %d %s", status, errs)
	}
	if _, errs, status := runCmd(t, "", "-password-env", "GOFAST_TEST_UNSET_VARIABLE", good); status != 2 || !strings.Contains(errs, "is not set") {
		t.Errorf("unset: status %d %s", status, errs)
	}
	if _, _, status := runCmd(t, "", "-password", "x", "-password-env", "GOFAST_TEST_PASSWORD", good); status != 2 {
		t.Errorf("both: status %d", status)
	}
}

// The password reaches the reader: an encrypted workbook is refused
// without it, read with it given by -password-env, and refused with a
// wrong one, each error named by its kind.
func TestPasswordEnvReadsEncrypted(t *testing.T) {
	p := filepath.Join("testdata", "encrypted.xlsx")
	kind := func(args ...string) string {
		t.Helper()
		out, _, _ := runCmd(t, "", append(append([]string{"-envelope", "-quiet"}, args...), p)...)
		es := envelopes(t, out)
		if len(es) != 1 {
			t.Fatalf("%q: %q", args, out)
		}
		if es[0].Error != nil {
			return es[0].Error.Kind
		}
		return "read"
	}
	if k := kind(); k != "password_required" {
		t.Errorf("no password: %s", k)
	}
	t.Setenv("GOFAST_TEST_PASSWORD", "s3cret")
	if k := kind("-password-env", "GOFAST_TEST_PASSWORD"); k != "read" {
		t.Errorf("right password: %s", k)
	}
	t.Setenv("GOFAST_TEST_PASSWORD", "wrong")
	if k := kind("-password-env", "GOFAST_TEST_PASSWORD"); k != "wrong_password" {
		t.Errorf("wrong password: %s", k)
	}
}
