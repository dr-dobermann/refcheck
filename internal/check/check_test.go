package check

import (
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/criteria"
	"github.com/dr-dobermann/refcheck/internal/design"
)

// write writes a file and returns its path. A file without a text is not
// written and has no path.
func write(t *testing.T, path, text string) string {
	t.Helper()

	if text == "" {
		return ""
	}

	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))

	return path
}

// rules returns the criteria of two texts in a new current directory.
func rules(t *testing.T, before, after string) *criteria.Criteria {
	t.Helper()
	t.Chdir(t.TempDir())

	forms, err := design.NewForms(design.DefaultID, design.DefaultSection)
	require.NoError(t, err)

	c, err := criteria.Read(write(t, "old.md", before), write(t, "new.md", after), forms)
	require.NoError(t, err)

	return c
}

// writer counts the writes.
type writer struct {
	text   strings.Builder
	writes int
}

func (w *writer) Write(p []byte) (int, error) {
	w.writes++

	return w.text.Write(p)
}

const (
	doc     = "# ADR-1: A\n\n## 1. B\n\nold\n"
	docNew  = "# ADR-1: A\n\n## 1. B\n\nnew\n"
	section = "ADR-1, §1: changed\n- ## 1. B\n-\n- old\n+ ## 1. B\n+\n+ new\n"
	wrong   = ":1: ADR-1, §9: no such section\n\n"
)

func TestFiles_SRD001_T8(t *testing.T) {
	r := rules(t, doc, docNew)
	write(t, "wrong.go", "ADR-1, §9")
	write(t, "affected.go", "ADR-1, §1")
	write(t, "both.go", "ADR-1, §9\nADR-1, §1")
	write(t, "correct.go", "ADR-2, §1")
	require.NoError(t, os.Mkdir("dir", 0o700))

	both := "both.go:1: ADR-1, §9: no such section\n\n" + section + "  both.go:2\n\n"
	affected := section + "  affected.go:1\n\n"

	for name, c := range map[string]struct {
		files                      []string
		reports, details, failures string
		want                       Result
		writes, detailed           int
	}{
		"none":    {},
		"nothing": {files: []string{"correct.go"}, details: "correct.go: nothing to report\n", want: Result{Processed: 1}, detailed: 1},
		"all in order": {
			files:   []string{"wrong.go", "both.go", "correct.go", "affected.go", "wrong.go"},
			reports: "wrong.go" + wrong + both + affected + "wrong.go" + wrong,
			details: "wrong.go" + wrong + both + "correct.go: nothing to report\n" + affected + "wrong.go" + wrong,
			want:    Result{Processed: 5, Findings: 4, Wrong: 3}, writes: 4, detailed: 5,
		},
		"failures around": {
			files:   []string{"absent.go", "wrong.go", "dir", "affected.go", "none.go"},
			reports: "wrong.go" + wrong + affected, details: "wrong.go" + wrong + affected,
			failures: "open absent.go: no such file or directory\nread dir: is a directory\nopen none.go: no such file or directory\n",
			want:     Result{Processed: 5, Findings: 2, Wrong: 1, Failed: 3}, writes: 2, detailed: 2,
		},
	} {
		for _, verbose := range []bool{false, true} {
			var (
				reports  writer
				failures strings.Builder
			)

			got, err := Run(r, c.files, Options{Reports: &reports, Failures: log.New(&failures, "", 0), Verbose: verbose})
			require.NoError(t, err, name)
			assert.Equal(t, c.want, got, name)
			assert.Equal(t, c.failures, failures.String(), name)

			want, writes := c.reports, c.writes
			if verbose {
				want, writes = c.details, c.detailed
			}

			assert.Equal(t, want, reports.text.String(), name)
			assert.Equal(t, writes, reports.writes, name)
		}
	}
}

func TestResult_SRD001_T8(t *testing.T) {
	assert.Equal(t, "Files: 4 processed, 3 with findings (2 with wrong references), 1 failed\n",
		Result{Processed: 4, Findings: 3, Wrong: 2, Failed: 1}.String())
}

type failingWriter struct{ writes int }

func (w *failingWriter) Write([]byte) (int, error) {
	w.writes++

	return 0, errors.New("disk is full")
}

func TestOutputFailure_SRD001_T8(t *testing.T) {
	r := rules(t, doc, docNew)
	write(t, "a.go", "ADR-1, §9")

	var out failingWriter

	_, err := Run(r, []string{"a.go", "a.go"}, Options{Reports: &out, Failures: log.Default()})
	assert.EqualError(t, err, "disk is full")
	assert.Equal(t, 1, out.writes)
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	r := rules(t, doc, "")
	write(t, "a", "ADR-1")

	var reports, failures strings.Builder

	out := Options{Reports: &reports, Failures: log.New(&failures, "", 0), Verbose: true}

	for want, call := range map[string]func() (Result, error){
		"Run: nil criteria":           func() (Result, error) { return Run(nil, nil, out) },
		"Run: nil writer of reports":  func() (Result, error) { return Run(r, nil, Options{Failures: out.Failures}) },
		"Run: nil logger of failures": func() (Result, error) { return Run(r, nil, Options{Reports: io.Discard}) },
		"Run: empty path of file 1":   func() (Result, error) { return Run(r, []string{"", "a"}, out) },
		"Run: empty path of file 2":   func() (Result, error) { return Run(r, []string{"a", ""}, out) },
	} {
		got, err := call()
		assert.EqualError(t, err, want)
		assert.Empty(t, got, want)
	}

	// The parameters are checked before the first file.
	assert.Empty(t, reports.String())
	assert.Empty(t, failures.String())
}
