// Command refcheck checks the references from files to one design document.
package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"

	"github.com/dr-dobermann/refcheck/internal/check"
	"github.com/dr-dobermann/refcheck/internal/criteria"
	"github.com/dr-dobermann/refcheck/internal/design"
)

// Exit codes besides 0 (SRD-001, FR-9).
const (
	exitWrong   = 1
	exitFailure = 2
)

const usage = `Usage: refcheck [-v] [-id <form>] [-section <form>] [-old <file>] [-new <file>]
                [-unreferenced <scope>] [--] [<file>...]

Checks the references from the files to one design document. Prints a report for
every file with findings: one line per wrong reference, path:line: message, and
with both versions every changed or removed point that the file refers to, its
old and new text and the places.

  -old <file>  the old version of the document
  -new <file>  the new version of the document; without it the document is
               removed, and every reference to it is wrong
  -id <form>   the regular expression of a document identifier, by default
               ` + design.DefaultID + `
  -section <form>
               the regular expression of a section number, by default
               ` + design.DefaultSection + `
  -unreferenced <scope>
               after the reports, list the points of the new version that no
               file refers to; the exit code does not depend on them. A scope
               is sections, items, rows or points, which means all three; with
               a section and a comma before it, only those inside the section:
               '§1, rows', 'Appendix A, items'
  -v           also name the files without findings and count all the files

Both forms hold for the document and the references. A form describes the whole
text and must not fit an empty one. With -id or -section, but without a version
and files, only the forms are checked.

A file that cannot be checked does not stop the others.

Exit codes: 0 without wrong references, 1 with wrong references, 2 if anything
could not be checked.
`

func main() {
	log.SetFlags(0)
	log.SetPrefix("refcheck: ")

	args, err := parseArgs(os.Args[1:])
	if err != nil {
		fatal(err)
	}

	if args.formsOnly {
		return
	}

	rules, err := criteria.Read(args.oldPath, args.newPath, args.forms)
	if err != nil {
		fatal(err)
	}

	var list *criteria.List

	if args.scope != nil {
		if list, err = rules.List(*args.scope); err != nil {
			fatal(err)
		}
	}

	result, err := check.Run(rules, args.files,
		check.Options{
			Reports: os.Stdout, Failures: log.Default(), Document: args.newPath, List: list,
			Verbose: args.verbose,
		})
	if err != nil {
		fatal(err)
	}

	if args.verbose {
		output(result.String())
	}

	if result.Failed > 0 {
		os.Exit(exitFailure)
	}

	if result.Wrong > 0 {
		os.Exit(exitWrong)
	}
}

// output prints the text to stdout.
func output(text string) {
	if _, err := os.Stdout.WriteString(text); err != nil {
		fatal(err)
	}
}

// fatal prints the error to stderr and ends the program.
func fatal(err error) {
	log.Print(err)
	os.Exit(exitFailure)
}

// arguments are the arguments of the command line. A path of a version is empty
// if the version is not given.
type arguments struct {
	forms *design.Forms
	// scope is nil if no points are to be listed.
	scope            *design.Scope
	oldPath, newPath string
	files            []string
	verbose          bool
	// formsOnly is set if there is nothing to check but the forms.
	formsOnly bool
}

// parseArgs reads the arguments. An error contains the help. If the user asks
// for the help, parseArgs prints it and ends the program.
func parseArgs(list []string) (arguments, error) {
	var args arguments

	set := flag.NewFlagSet("refcheck", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.BoolVar(&args.verbose, "v", false, "")

	var id, section, scope string

	for name, value := range map[string]*string{
		"old": &args.oldPath, "new": &args.newPath, "id": &id, "section": &section,
		"unreferenced": &scope,
	} {
		set.Func(name, "", setOnce(value))
	}

	err := set.Parse(list)
	if errors.Is(err, flag.ErrHelp) {
		output(usage)
		os.Exit(0)
	}

	if err != nil {
		return arguments{}, withHelp(err)
	}

	args.files = set.Args()

	if args.oldPath == "" && args.newPath == "" {
		args.formsOnly = len(args.files) == 0 && (id != "" || section != "") && scope == ""
		if !args.formsOnly {
			return arguments{}, withHelp(errors.New("neither -old nor -new is given"))
		}
	}

	args.forms, err = design.NewForms(cmp.Or(id, design.DefaultID), cmp.Or(section, design.DefaultSection))
	if err != nil {
		return arguments{}, withHelp(err)
	}

	if scope != "" {
		if args.scope, err = parseScope(scope, args); err != nil {
			return arguments{}, withHelp(err)
		}
	}

	if i := slices.Index(args.files, ""); i >= 0 {
		return arguments{}, withHelp(fmt.Errorf("empty path of file %d", i+1))
	}

	return args, nil
}

// parseScope reads the scope of the points to list.
func parseScope(text string, args arguments) (*design.Scope, error) {
	if args.newPath == "" {
		return nil, errors.New("-unreferenced needs -new")
	}

	scope, err := design.ParseScope(text, args.forms)

	return &scope, err
}

// withHelp adds the help to an error in the arguments.
func withHelp(err error) error {
	return fmt.Errorf("%w\n\n%s", err, usage)
}

// setOnce returns the function of a flag that sets the text. It refuses an empty
// text and a second one.
func setOnce(text *string) func(string) error {
	return func(value string) error {
		if value == "" {
			return errors.New("empty value")
		}

		if *text != "" {
			return errors.New("given twice")
		}

		*text = value

		return nil
	}
}
