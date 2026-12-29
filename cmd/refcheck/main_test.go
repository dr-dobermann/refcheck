package main

import (
	"io"
	"os"
	"os/exec"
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

// asCommand is the variable that turns the test binary into refcheck.
const asCommand = "REFCHECK_TEST_COMMAND"

func TestMain(m *testing.M) {
	if os.Getenv(asCommand) != "" {
		main()
		os.Exit(0)
	}

	os.Exit(m.Run())
}

// start runs refcheck as a process and returns its exit code.
func start(stdout, stderr io.Writer, args ...string) int {
	cmd := exec.Command(os.Args[0], args...)
	// The race detector sleeps for a second at every exit by default.
	cmd.Env = append(os.Environ(), asCommand+"=1", "GORACE=atexit_sleep_ms=0")
	cmd.Stdout, cmd.Stderr = stdout, stderr
	_ = cmd.Run() // A failed start has the code -1, which no test expects.

	return cmd.ProcessState.ExitCode()
}

func call(args ...string) (code int, stdout, stderr string) {
	var out, messages strings.Builder

	code = start(&out, &messages, args...)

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
		`invalid value "" for flag -new: empty value`:       {"-new", ""},
		`invalid value "" for flag -old: empty value`:       {"-old=", "-new", "new.md"},
		"empty path of file 1":                              {"-new", "new.md", "", "retry.go"},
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
		"open absent.md: no": {"-new", "absent.md", "retry.go", "absent.go"},
	} {
		code, stdout, stderr := call(args...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Contains(t, stderr, want, args)
		assert.NotContains(t, stderr, "Usage", args)
	}

}

func TestForms_SRD002_T5(t *testing.T) {
	write(t, map[string]string{
		"adr.md":  "# ADR-1: A\n\n## 2.13b B\n",
		"rfc.md":  "# RFC/7: A\n\n## 2.13 B\n\n## 2.14b C\n",
		"code.go": "ADR-1, §2.13b RFC/7, §2.13b RFC/7, §2.14",
	})

	code, stdout, stderr := call("-new", "adr.md", "code.go")
	assert.Equal(t, 0, code)
	assert.Empty(t, stdout+stderr)

	const attached = `code.go:1: %s, §2.13: a letter, a digit or "_" is attached to the number` + "\n"

	digits := `[0-9]+(?:\.[0-9]+)*`

	code, stdout, _ = call("-section", digits, "-new", "adr.md", "code.go")
	assert.Equal(t, 1, code)
	assert.Equal(t, strings.Replace(attached, "%s", "ADR-1", 1)+"\n", stdout)

	code, stdout, _ = call("-id", `RFC/[0-9]+`, "-section="+digits, "-new", "rfc.md", "code.go")
	assert.Equal(t, 1, code)
	assert.Equal(t, strings.Replace(attached, "%s", "RFC/7", 1)+"code.go:1: RFC/7, §2.14: no such section\n\n", stdout)

	code, _, stderr = call("-id", `RFC/[0-9]+`, "-new", "adr.md")
	assert.Equal(t, 2, code)
	assert.Contains(t, stderr, "adr.md: not a design document")

	// Wrong forms are wrong arguments: no file is read.
	for want, args := range map[string][]string{
		`NewForms: invalid id: error parsing regexp: missing closing ): ` + "`(`":      {"-id", "("},
		`NewForms: invalid section: error parsing regexp: missing closing ): ` + "`(`": {"-section", "("},
		`NewForms: invalid id: "A*" fits an empty text`:                                {"-id", "A*"},
		`NewForms: invalid section: "1*" fits an empty text`:                           {"-section", "1*"},
		`invalid value "" for flag -id: empty value`:                                   {"-id", ""},
		`invalid value "" for flag -section: empty value`:                              {"-section", ""},
		`invalid value "B" for flag -id: given twice`:                                  {"-id", "A", "-id", "B"},
		`invalid value "2" for flag -section: given twice`:                             {"-section", "1", "-section", "2"},
	} {
		code, stdout, stderr := call(append(args, "-new", "absent.md")...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Equal(t, "refcheck: "+want+"\n\n"+usage, stderr, args)

		// The same without a document.
		code, stdout, stderr = call(args...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Equal(t, "refcheck: "+want+"\n\n"+usage, stderr, args)
	}

	for _, args := range [][]string{{"-id", "A"}, {"-section", "1"}, {"-v", "-id", "A", "-section", "1"}} {
		code, stdout, stderr := call(args...)
		assert.Equal(t, 0, code, args)
		assert.Empty(t, stdout+stderr, args)
	}

	// Files without a document are no check of the forms.
	code, _, stderr = call("-id", "A", "code.go")
	assert.Equal(t, 2, code)
	assert.Contains(t, stderr, "neither -old nor -new is given")
}

func TestFileOrder_SRD001_T8(t *testing.T) {
	example(t)

	for _, name := range []string{"z.go", "-x.go", "a.go"} {
		require.NoError(t, os.WriteFile(name, []byte("ADR-01, §2"), 0o600))
	}

	const wrong = ":1: ADR-01, §2: no such section\n\n"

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
			stdout: "ADR-01: changed\n  all.go:3  var x\n\n",
		},
		"new only":      {args: []string{"-new", "new.md", "retry.go"}, code: 1, stdout: exampleProblems},
		"no files":      {args: []string{"-old", "old.md", "-new", "new.md"}},
		"old only":      {args: []string{"-old", "old.md", "old.md"}, code: 1, stdout: "old.md:1: ADR-01: no such document\n\n"},
		"old, no files": {args: []string{"-old", "old.md"}},
		"verbose": {
			args: []string{"-v", "-new", "new.md", "retry.go", "all.go"}, code: 1,
			stdout: exampleProblems + "all.go: nothing to report\nFiles: 2 processed, 1 with findings (1 with wrong references), 0 failed\n",
		},
		"verbose, no files": {
			args: []string{"-new", "new.md", "-v"}, stdout: "Files: 0 processed, 0 with findings (0 with wrong references), 0 failed\n",
		},
		"help":         {args: []string{"-h"}, stdout: usage},
		"long help":    {args: []string{"--help"}, stdout: usage},
		"help and all": {args: []string{"-new", "new.md", "-h", "-zzz", "absent"}, stdout: usage},
	} {
		code, stdout, stderr := call(c.args...)
		assert.Equal(t, c.code, code, name)
		assert.Equal(t, c.stdout, stdout, name)
		assert.Empty(t, stderr, name)
	}
}

// A file that cannot be checked hides nothing, and the code is 2 whatever else is
// found.
func TestIncomplete_SRD001_T8(t *testing.T) {
	example(t)

	const absent = "refcheck: open absent.go: no such file or directory\n"

	code, stdout, stderr := call("-new", "new.md", "absent.go", "retry.go", "-old")
	assert.Equal(t, 2, code)
	assert.Equal(t, exampleProblems, stdout)
	assert.Equal(t, absent+"refcheck: open -old: no such file or directory\n", stderr)

	code, stdout, stderr = call("-v", "-new", "new.md", "absent.go", "new.md")
	assert.Equal(t, 2, code)
	assert.Equal(t, "new.md: nothing to report\nFiles: 2 processed, 0 with findings (0 with wrong references), 1 failed\n", stdout)
	assert.Equal(t, absent, stderr)
}

func TestHelp_SRD001_T8(t *testing.T) {
	_, help, _ := call("-h")
	help = strings.Join(strings.Fields(help), " ")

	for _, want := range []string{
		"Usage: refcheck [-v] [-id <form>] [-section <form>] [-old <file>] [-new <file>] [-unreferenced <scope>] [--] [<file>...] ",
		"-old <file> the old version of the document",
		"-new <file> the new version of the document; without it the document is removed, and every reference to it is wrong",
		"-unreferenced <scope> after the reports, list the points of the new version that no file refers to; " +
			"the exit code does not depend on them. A scope is sections, items, rows or points, which means all three; " +
			"with a section and a comma before it, only those inside the section: '§1, rows', 'Appendix A, items' -v ",
		"-v also name the files without findings and count all the files",
		"-id <form> the regular expression of a document identifier, by default (?:SAD|ADR)-[0-9]+(?:\\.[0-9]+)* ",
		"-section <form> the regular expression of a section number, by default [0-9]+[a-z]?(?:\\.[0-9]+[a-z]?)* ",
		"Both forms hold for the document and the references. A form describes the whole text and must not fit an empty one. " +
			"With -id or -section, but without a version and files, only the forms are checked.",
		"Prints a report for every file with findings: one line per wrong reference, path:line: message, " +
			"and with both versions every changed or removed point that the file refers to, " +
			"its old and new text and the places.",
		"A file that cannot be checked does not stop the others.",
		"Exit codes: 0 without wrong references, 1 with wrong references, 2 if anything could not be checked.",
	} {
		assert.Contains(t, help, want)
	}
}

func TestOutputFailure_SRD001_T8(t *testing.T) {
	example(t)

	// Nothing can be written to a file that is open for reading.
	readOnly, err := os.Open("old.md")
	require.NoError(t, err)
	t.Cleanup(func() { _ = readOnly.Close() })

	for _, args := range [][]string{{"-h"}, {"-new", "new.md", "retry.go"}, {"-v", "-new", "new.md"}} {
		var stderr strings.Builder

		assert.Equal(t, 2, start(readOnly, &stderr, args...), args)
		assert.Equal(t, "refcheck: write /dev/stdout: bad file descriptor\n", stderr.String(), args)
	}

	// Without output nothing is written, so nothing can fail.
	assert.Equal(t, 0, start(readOnly, readOnly, "-new", "new.md"))
}
