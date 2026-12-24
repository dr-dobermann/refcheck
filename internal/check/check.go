// Package check resolves the references of files to one design document
// (SRD-001, FR-6).
package check

import (
	"errors"
	"fmt"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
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

// Problem is a wrong reference.
type Problem struct {
	// Path is the path of the file.
	Path string
	// Message tells what is wrong (SRD-001, §5).
	Message string
	// Line is the line of the file, from 1.
	Line int
}

// Run returns the wrong references to the document in the order of the files
// and of their text. References to other documents are ignored.
func Run(versions Versions, files []File) ([]Problem, error) {
	if err := versions.validate(); err != nil {
		return nil, fmt.Errorf("Run: invalid versions: %w", err)
	}

	var problems []Problem

	for i, file := range files {
		if file.Path == "" {
			return nil, fmt.Errorf("Run: empty path of file %d", i+1)
		}

		found, err := versions.check(file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Path, err)
		}

		problems = append(problems, found...)
	}

	return problems, nil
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

// check returns the wrong references of one file.
func (v Versions) check(file File) ([]Problem, error) {
	refs, err := reference.Find(file.Content, v.rowNames)
	if err != nil {
		return nil, err
	}

	var problems []Problem

	for _, ref := range refs {
		if ref.ID != v.id() {
			continue
		}

		message, err := v.message(ref)
		if err != nil {
			return nil, err
		}

		if message != "" {
			problems = append(problems, Problem{Path: file.Path, Line: ref.Line, Message: message})
		}
	}

	return problems, nil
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
