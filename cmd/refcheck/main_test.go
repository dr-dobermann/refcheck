package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The example of SRD-001, §5.
const (
	exampleOld = `# ADR-01: Retries

## 1. Policy

1. Wait one second.
2. Retry at most 3 times.

## 2. Log

Every retry is logged.
`
	exampleNew = `# ADR-01: Retries

## 1. Policy

1. Wait one second.
2. Retry at most 5 times.
`
	exampleCode = `package retry

// Limit is the number of attempts (ADR-01, §1,
// item 2).
const Limit = 3

// Pause follows ADR-01 v.2, §1 and Log follows ADR-01, §1 and §2.
func Pause() {}
`
	// exampleProblems are the lines without a comparison.
	exampleProblems = `retry.go:7: ADR-01: a reference must not contain a version
retry.go:7: ADR-01, §2: no such section
`
	exampleOutput = `retry.go:7: ADR-01: a reference must not contain a version
retry.go:7: ADR-01, §2: no such section

ADR-01, §1, item 2: changed
- Retry at most 3 times.
+ Retry at most 5 times.
  retry.go:3  const Limit
  retry.go:7  func Pause

ADR-01, §2: removed
- ## 2. Log
-
- Every retry is logged.
  retry.go:7  func Pause
`
)

// write creates the files in a new directory and makes it the current one.
func write(t *testing.T, files map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())

	for name, content := range files {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
	}
}

func example(t *testing.T) {
	t.Helper()
	write(t, map[string]string{"old.md": exampleOld, "new.md": exampleNew, "retry.go": exampleCode})
}

func call(args ...string) (code int, stdout, stderr string) {
	var out, messages strings.Builder

	code = run(args, &out, &messages)

	return code, out.String(), messages.String()
}

func TestArguments_SRD001_T1(t *testing.T) {
	example(t)
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
	}
	write("other.md", "# ADR-02: Other")
	write("notes.md", "# Notes\n\n# ADR-01: Retries")
	write("-x.go", "ADR-01, §2")
	require.NoError(t, os.Mkdir("dir", 0o700))

	// Wrong arguments are explained with the help.
	for want, args := range map[string][]string{
		"neither -old nor -new is given":                    {},
		"neither -old nor -new is given ":                   {"retry.go"},
		`invalid value "" for flag -new: empty path`:        {"-new", ""},
		`invalid value "" for flag -old: empty path`:        {"-old=", "-new", "new.md"},
		"empty path of file 2":                              {"-new", "new.md", "retry.go", ""},
		`invalid value "old.md" for flag -new: given twice`: {"-new", "new.md", "-new", "old.md"},
		"flag needs an argument: -old":                      {"-old"},
		"flag provided but not defined: -root":              {"-root", "."},
		"flag provided but not defined: -x.go":              {"-new", "new.md", "-x.go"},
	} {
		code, stdout, stderr := call(args...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Equal(t, "refcheck: "+strings.TrimSpace(want)+"\n\n"+usage, stderr, args)
	}

	// The other errors name the file.
	for want, args := range map[string][]string{
		"open absent.md: ":                {"-old", "absent.md", "-new", "new.md"},
		"open absent.md:":                 {"-new", "absent.md"},
		"read dir: ":                      {"-new", "dir"},
		"notes.md: not a design":          {"-new", "notes.md"},
		"notes.md: not a design document": {"-old", "notes.md"},
		"two different documents: other.md is ADR-02, new.md is ADR-01": {"-old", "other.md", "-new", "new.md"},
		"open absent.go: ": {"-new", "new.md", "retry.go", "absent.go"},
		"read dir:":        {"-new", "new.md", "retry.go", "dir"},
		"open -old: ":      {"-new", "new.md", "retry.go", "-old", "old.md"},
	} {
		code, stdout, stderr := call(args...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Contains(t, stderr, want, args)
		assert.NotContains(t, stderr, "Usage", args)
	}

}

func TestFileOrder_SRD001_T8(t *testing.T) {
	example(t)

	for _, name := range []string{"z.go", "-x.go", "a.go"} {
		require.NoError(t, os.WriteFile(name, []byte("ADR-01, §2"), 0o600))
	}

	const wrong = ":1: ADR-01, §2: no such section\n"

	for range 2 {
		code, stdout, stderr := call("-new", "new.md", "--", "-x.go", "z.go", "a.go", "./z.go", "z.go")
		assert.Equal(t, 1, code)
		assert.Equal(t, "-x.go"+wrong+"z.go"+wrong+"a.go"+wrong+"./z.go"+wrong+"z.go"+wrong, stdout)
		assert.Empty(t, stderr)
	}
}

func TestExample_SRD001_T8(t *testing.T) {
	example(t)

	for range 2 {
		code, stdout, stderr := call("-old", "old.md", "-new", "new.md", "retry.go")
		assert.Equal(t, 1, code)
		assert.Equal(t, exampleOutput, stdout)
		assert.Empty(t, stderr)
	}
}

func TestExitCodes_SRD001_T8(t *testing.T) {
	example(t)
	require.NoError(t, os.WriteFile("all.go", []byte("package a\n\nvar x = 1 // ADR-01"), 0o600))

	for name, c := range map[string]struct {
		stdout string
		args   []string
		code   int
	}{
		"correct": {args: []string{"-new", "old.md", "new.md"}},
		"changes only": {
			args:   []string{"-old", "old.md", "-new", "new.md", "all.go"},
			stdout: "ADR-01: changed\n  all.go:3  var x\n",
		},
		"no files":      {args: []string{"-old", "old.md", "-new", "new.md"}},
		"old only":      {args: []string{"-old", "old.md", "old.md"}, code: 1, stdout: "old.md:1: ADR-01: no such document\n"},
		"old, no files": {args: []string{"-old", "old.md"}},
		"help":          {args: []string{"-h"}, stdout: usage},
		"long help":     {args: []string{"--help"}, stdout: usage},
		"help and all":  {args: []string{"-new", "new.md", "-h", "-zzz", "absent"}, stdout: usage},
	} {
		code, stdout, stderr := call(c.args...)
		assert.Equal(t, c.code, code, name)
		assert.Equal(t, c.stdout, stdout, name)
		assert.Empty(t, stderr, name)
	}
}

func TestHelp_SRD001_T8(t *testing.T) {
	_, help, _ := call("-h")
	help = strings.Join(strings.Fields(help), " ")

	for _, want := range []string{
		"Usage: refcheck [-old <file>] [-new <file>] [--] [<file>...] ",
		"-old <file> the old version of the document",
		"-new <file> the new version of the document; without it the document is removed",
		"Exit codes: 0 without wrong references, 1 with wrong references, 2 if the check could not run.",
	} {
		assert.Contains(t, help, want)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk is full") }

func TestOutputFailure_SRD001_T8(t *testing.T) {
	example(t)

	for _, args := range [][]string{{"-h"}, {"-new", "new.md", "retry.go"}} {
		var stderr strings.Builder

		assert.Equal(t, 2, run(args, failingWriter{}, &stderr), args)
		assert.Equal(t, "refcheck: disk is full\n", stderr.String(), args)
	}

	// Without output nothing is written, so nothing can fail.
	assert.Equal(t, 0, run([]string{"-new", "new.md"}, failingWriter{}, failingWriter{}))
}

// TestMain_SRD001_T8 uses the real streams, so it sees what package flag would
// print by itself.
func TestMain_SRD001_T8(t *testing.T) {
	args, stdout, stderr := os.Args, os.Stdout, os.Stderr

	t.Cleanup(func() { os.Args, os.Stdout, os.Stderr, exit = args, stdout, stderr, os.Exit })
	example(t)

	for _, c := range []struct {
		stdout, stderr string
		args           []string
		code           int
	}{
		{args: []string{"-new", "new.md", "retry.go"}, code: 1, stdout: exampleProblems},
		{args: []string{"-h"}, stdout: usage},
		{args: []string{"-x"}, code: 2, stderr: "refcheck: flag provided but not defined: -x\n\n" + usage},
	} {
		streams := t.TempDir()
		out, err := os.Create(filepath.Join(streams, "out"))
		require.NoError(t, err)
		messages, err := os.Create(filepath.Join(streams, "err"))
		require.NoError(t, err)

		code := -1
		exit = func(c int) { code = c }
		os.Args, os.Stdout, os.Stderr = append([]string{"refcheck"}, c.args...), out, messages

		main()
		require.NoError(t, out.Close())
		require.NoError(t, messages.Close())

		printed, err := os.ReadFile(out.Name())
		require.NoError(t, err)
		complaint, err := os.ReadFile(messages.Name())
		require.NoError(t, err)

		assert.Equal(t, c.code, code, c.args)
		assert.Equal(t, c.stdout, string(printed), c.args)
		assert.Equal(t, c.stderr, string(complaint), c.args)
	}
}
