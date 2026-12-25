// Command refcheck checks the references from files to one design document.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/dr-dobermann/refcheck/internal/check"
	"github.com/dr-dobermann/refcheck/internal/design"
)

// Exit codes besides 0 (SRD-001, FR-9).
const (
	exitWrong   = 1
	exitFailure = 2
)

const usage = `Usage: refcheck [-old <file>] [-new <file>] [--] [<file>...]

Checks the references from the files to one design document. Prints one line per
wrong reference, path:line: message. With both versions also prints every
changed or removed point, its old and new text and the places that refer to it.

  -old <file>  the old version of the document
  -new <file>  the new version of the document; without it the document is
               removed, and every reference to it is wrong

Exit codes: 0 without wrong references, 1 with wrong references, 2 if the check
could not run.`

func main() {
	args, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		output(usage + "\n")

		return
	}

	if err != nil {
		fatal(fmt.Errorf("%w\n\n%s", err, usage))
	}

	versions, err := readVersions(args.oldPath, args.newPath)
	if err != nil {
		fatal(err)
	}

	files, err := readFiles(args.files)
	if err != nil {
		fatal(err)
	}

	report, err := check.Run(versions, files)
	if err != nil {
		fatal(err)
	}

	output(report.String())

	if len(report.Problems) > 0 {
		os.Exit(exitWrong)
	}
}

// output prints the text to stdout. Without a text nothing can fail.
func output(text string) {
	if text == "" {
		return
	}

	if _, err := os.Stdout.WriteString(text); err != nil {
		fatal(err)
	}
}

// fatal prints the error to stderr and ends the program.
func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, "refcheck:", err)

	os.Exit(exitFailure)
}

// arguments are the arguments of the command line. A path of a version is empty
// if the version is not given.
type arguments struct {
	oldPath, newPath string
	files            []string
}

// parseArgs reads the arguments. The error is flag.ErrHelp if the user asks for
// help.
func parseArgs(list []string) (arguments, error) {
	var args arguments

	set := flag.NewFlagSet("refcheck", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.Func("old", "", setOnce(&args.oldPath))
	set.Func("new", "", setOnce(&args.newPath))

	if err := set.Parse(list); err != nil {
		return arguments{}, err
	}

	if args.oldPath == "" && args.newPath == "" {
		return arguments{}, errors.New("neither -old nor -new is given")
	}

	args.files = set.Args()

	if i := slices.Index(args.files, ""); i >= 0 {
		return arguments{}, fmt.Errorf("empty path of file %d", i+1)
	}

	return args, nil
}

// setOnce returns the function of a flag that sets the path. It refuses an empty
// path and a second one.
func setOnce(path *string) func(string) error {
	return func(value string) error {
		if value == "" {
			return errors.New("empty path")
		}

		if *path != "" {
			return errors.New("given twice")
		}

		*path = value

		return nil
	}
}

// readVersions reads the versions of the document.
func readVersions(oldPath, newPath string) (check.Versions, error) {
	before, err := readDocument(oldPath)
	if err != nil {
		return check.Versions{}, err
	}

	after, err := readDocument(newPath)
	if err != nil {
		return check.Versions{}, err
	}

	if before != nil && after != nil && before.ID() != after.ID() {
		return check.Versions{}, fmt.Errorf("two different documents: %s is %s, %s is %s",
			oldPath, before.ID(), newPath, after.ID())
	}

	return check.Versions{Old: before, New: after}, nil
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

// readFiles reads the files that may refer to the document.
func readFiles(paths []string) ([]check.File, error) {
	files := make([]check.File, 0, len(paths))

	for _, path := range paths {
		content, err := os.ReadFile(path) //nolint:gosec // The user names the files.
		if err != nil {
			return nil, err
		}

		files = append(files, check.File{Path: path, Content: content})
	}

	return files, nil
}
