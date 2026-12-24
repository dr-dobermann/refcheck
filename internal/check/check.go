// Package check resolves the references of files to one design document
// and finds those that a change of the document affects (SRD-001, FR-6, FR-7).
package check

import (
	"errors"
	"fmt"
	"slices"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// Versions are the versions of one document. One of them may be nil: a new
// document has no old version, a removed one has no new version.
type Versions struct {
	Old, New *design.Document
}

// File is a file that may refer to the document.
type File struct {
	// Path is printed as it is.
	Path    string
	Content []byte
}

// Run checks the references of the files to the document. References to other
// documents are ignored.
func Run(versions Versions, files []File) (Report, error) {
	if err := versions.validate(); err != nil {
		return Report{}, fmt.Errorf("Run: invalid versions: %w", err)
	}

	c := checker{Versions: versions}

	if versions.Old != nil && versions.New != nil {
		if err := c.compare(); err != nil {
			return Report{}, err
		}
	}

	for i, file := range files {
		if file.Path == "" {
			return Report{}, fmt.Errorf("Run: empty path of file %d", i+1)
		}

		if err := c.check(file); err != nil {
			return Report{}, fmt.Errorf("%s: %w", file.Path, err)
		}
	}

	// What affects no reference is not reported.
	c.report.Groups = slices.DeleteFunc(c.groups, func(g Group) bool { return len(g.References) == 0 })

	return c.report, nil
}

// validate tells what is wrong with the versions, or returns nil.
func (v Versions) validate() error {
	switch {
	case v.Old == nil && v.New == nil:
		return errors.New("neither an old nor a new version")
	case v.Old != nil && v.Old.ID() == "":
		return errors.New("the old version has no identifier")
	case v.New != nil && v.New.ID() == "":
		return errors.New("the new version has no identifier")
	case v.Old != nil && v.New != nil && v.Old.ID() != v.New.ID():
		return fmt.Errorf("the old version is %s, the new one is %s", v.Old.ID(), v.New.ID())
	default:
		return nil
	}
}

// id returns the identifier of the document.
func (v Versions) id() string {
	if v.New != nil {
		return v.New.ID()
	}

	return v.Old.ID()
}

// rowNames returns the names of the rows of a section in both versions. With
// the old names a reference to a removed row is not taken for one to a row with
// a shorter name.
func (v Versions) rowNames(id, section string) []string {
	if id != v.id() {
		return nil
	}

	var names []string

	for _, doc := range []*design.Document{v.Old, v.New} {
		// The errors are a nil document and an empty section: no names.
		if found, err := doc.RowNames(section); err == nil {
			names = append(names, found...)
		}
	}

	return names
}
