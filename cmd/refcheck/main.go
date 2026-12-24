// Command refcheck checks the references from files to one design document.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/dr-dobermann/refcheck/internal/check"
	"github.com/dr-dobermann/refcheck/internal/design"
)

// Exit codes (SRD-001, FR-9).
const (
	exitCorrect = iota
	exitWrong
	exitFailure
)

const usage = `Usage: refcheck [-old <file>] [-new <file>] [--] [<file>...]

Checks the references from the files to one design document. Prints one line per
wrong reference, path:line: message. With both versions also prints every
changed or removed point, its old and new text and the places that refer to it.

  -old <file>  the old version of the document
  -new <file>  the new version of the document; without it the document is
               removed, and every reference to it is wrong

Exit codes: 0 without wrong references, 1 with wrong references, 2 if the check
could not run.
`

// exit is replaced in the test of main.
var exit = os.Exit

func main() {
	exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	output, code := usage, exitCorrect

	in, err := parseArgs(args)

	switch {
	case err == nil:
		output, code, err = in.check()
	case errors.Is(err, flag.ErrHelp):
		err = nil
	default:
		err = fmt.Errorf("%w\n\n%s", err, strings.TrimSuffix(usage, "\n"))
	}

	if err == nil && output != "" {
		_, err = io.WriteString(stdout, output)
	}

	if err != nil {
		_, _ = fmt.Fprintln(stderr, "refcheck:", err)

		return exitFailure
	}

	return code
}

// input is what the arguments name.
type input struct {
	// versions are the paths of the versions of the document by flag.
	versions map[string]string
	files    []string
}

// The flags of the versions.
const (
	flagOld = "old"
	flagNew = "new"
)

// parseArgs reads the arguments. The error is flag.ErrHelp if the user asks for
// help.
func parseArgs(args []string) (input, error) {
	in := input{versions: map[string]string{}}

	set := flag.NewFlagSet("refcheck", flag.ContinueOnError)
	set.SetOutput(io.Discard)

	for _, name := range []string{flagOld, flagNew} {
		set.Func(name, "", func(path string) error {
			if path == "" {
				return errors.New("empty path")
			}

			if in.versions[name] != "" {
				return errors.New("given twice")
			}

			in.versions[name] = path

			return nil
		})
	}

	if err := set.Parse(args); err != nil {
		return input{}, err
	}

	if len(in.versions) == 0 {
		return input{}, errors.New("neither -old nor -new is given")
	}

	in.files = set.Args()

	if i := slices.Index(in.files, ""); i >= 0 {
		return input{}, fmt.Errorf("empty path of file %d", i+1)
	}

	return in, nil
}

// check reads the files and returns the output and the exit code.
func (in input) check() (string, int, error) {
	var (
		versions check.Versions
		err      error
	)

	if versions.Old, err = readDocument(in.versions[flagOld]); err != nil {
		return "", exitFailure, err
	}

	if versions.New, err = readDocument(in.versions[flagNew]); err != nil {
		return "", exitFailure, err
	}

	if versions.Old != nil && versions.New != nil && versions.Old.ID() != versions.New.ID() {
		return "", exitFailure, fmt.Errorf("two different documents: %s is %s, %s is %s",
			in.versions[flagOld], versions.Old.ID(), in.versions[flagNew], versions.New.ID())
	}

	files := make([]check.File, 0, len(in.files))

	for _, path := range in.files {
		content, readErr := os.ReadFile(path) //nolint:gosec // The user names the files.
		if readErr != nil {
			return "", exitFailure, readErr
		}

		files = append(files, check.File{Path: path, Content: content})
	}

	report, err := check.Run(versions, files)
	if err != nil {
		return "", exitFailure, err
	}

	if len(report.Problems) > 0 {
		return report.String(), exitWrong, nil
	}

	return report.String(), exitCorrect, nil
}

// readDocument reads a version of the document. It returns nil if the version
// is not given.
func readDocument(path string) (*design.Document, error) {
	if path == "" {
		return nil, nil
	}

	content, err := os.ReadFile(path) //nolint:gosec // The user names the file.
	if err != nil {
		return nil, err
	}

	doc, ok := design.Parse(content)
	if !ok {
		return nil, fmt.Errorf("%s: not a design document: "+
			"its first heading does not start with an identifier and a colon", path)
	}

	return doc, nil
}
