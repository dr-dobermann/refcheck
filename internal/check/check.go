// Package check applies the criteria of a design document to files (SAD-001,
// §3.4). It knows nothing of the document.
package check

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"

	"github.com/dr-dobermann/refcheck/internal/criteria"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// Options tell where the results go.
type Options struct {
	// Reports gets the report of every file in one write.
	Reports io.Writer
	// Failures gets the reason for every file that could not be checked.
	Failures *log.Logger
	// Verbose also reports the files without findings.
	Verbose bool
}

// Result has the numbers of files.
type Result struct {
	// Processed are all the files, Findings those with wrong or affected
	// references, Wrong those with wrong ones, and Failed those that could not
	// be checked.
	Processed, Findings, Wrong, Failed int
}

// String returns the line with the numbers (SRD-001, §5).
func (r Result) String() string {
	return fmt.Sprintf("Files: %d processed, %d with findings (%d with wrong references), %d failed\n",
		r.Processed, r.Findings, r.Wrong, r.Failed)
}

// Run checks every file on its own. A file that cannot be checked does not stop
// the others. The error tells that a parameter is invalid, and then nothing is
// checked, or that the reports cannot be written to the end.
func Run(rules *criteria.Criteria, files []string, options Options) (Result, error) {
	if rules == nil {
		return Result{}, errors.New("Run: nil criteria")
	}

	if options.Reports == nil {
		return Result{}, errors.New("Run: nil writer of reports")
	}

	if options.Failures == nil {
		return Result{}, errors.New("Run: nil logger of failures")
	}

	if i := slices.Index(files, ""); i >= 0 {
		return Result{}, fmt.Errorf("Run: empty path of file %d", i+1)
	}

	var result Result

	for _, path := range files {
		found, err := checkFile(rules, path, options)
		if err != nil {
			return Result{}, err
		}

		result.add(found)
	}

	return result, nil
}

// add adds the numbers of another result.
func (r *Result) add(other Result) {
	r.Processed += other.Processed
	r.Findings += other.Findings
	r.Wrong += other.Wrong
	r.Failed += other.Failed
}

// checkFile checks one file and prints its report. The error tells that the
// report cannot be written.
func checkFile(rules *criteria.Criteria, path string, options Options) (Result, error) {
	found, err := inspect(rules, path)
	if err != nil {
		options.Failures.Println(err)

		return Result{Processed: 1, Failed: 1}, nil
	}

	if found.empty() && !options.Verbose {
		return found.result(), nil
	}

	_, err = io.WriteString(options.Reports, found.String())

	return found.result(), err
}

// inspect reads one file and compares its references with the criteria.
func inspect(rules *criteria.Criteria, path string) (report, error) {
	content, err := os.ReadFile(path) //nolint:gosec // The user names the file.
	if err != nil {
		return report{}, err
	}

	refs, err := reference.Find(content, rules.RowNames)
	if err != nil {
		return report{}, fmt.Errorf("%s: %w", path, err)
	}

	found := report{path: path}

	err = errors.Join(
		found.addProblems(rules, refs),
		found.addAffected(rules, refs, declarationNames(path, content)),
	)
	if err != nil {
		return report{}, fmt.Errorf("%s: %w", path, err)
	}

	return found, nil
}
