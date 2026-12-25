// Package criteria tells what to look for in files: which references to one
// design document are wrong, and which changes of the document affect a
// reference (SRD-001, FR-6, FR-7). It knows nothing of the files.
package criteria

import (
	"errors"
	"fmt"
	"os"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// Criteria are derived from the versions of one document. No check changes
// them.
type Criteria struct {
	// before and after are the versions. One of them may be nil.
	before, after *design.Document
	changes       []Change
}

// Change is a changed or removed point, or the whole document if anything in it
// has changed.
type Change struct {
	// point is nil for the whole document.
	point *design.Change
	id    string
	// Point is the notation of the point, or the identifier of the document.
	Point string
	// Old and New are the texts of the point. A removed point has no new one,
	// and the document has neither.
	Old, New string
	Removed  bool
}

// Read derives the criteria from the versions of a document. One of the paths
// may be empty: a new document has no old version, a removed one has no new
// version.
func Read(oldPath, newPath string) (*Criteria, error) {
	if oldPath == "" && newPath == "" {
		return nil, errors.New("Read: neither an old nor a new version")
	}

	before, err := readDocument(oldPath)
	if err != nil {
		return nil, err
	}

	after, err := readDocument(newPath)
	if err != nil {
		return nil, err
	}

	if before == nil || after == nil {
		return &Criteria{before: before, after: after}, nil
	}

	if before.ID() != after.ID() {
		return nil, fmt.Errorf("two different documents: %s is %s, %s is %s",
			oldPath, before.ID(), newPath, after.ID())
	}

	changes, err := compare(before, after)
	if err != nil {
		return nil, err
	}

	return &Criteria{before: before, after: after, changes: changes}, nil
}

// readDocument reads a version of the document. It returns nil if the path is
// empty.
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

// compare returns the changes between two versions.
func compare(before, after *design.Document) ([]Change, error) {
	diff, err := design.Compare(before, after)
	if err != nil {
		return nil, err
	}

	id := after.ID()
	changes := make([]Change, 0, len(diff.Changes)+1)

	for i := range diff.Changes {
		point := &diff.Changes[i]
		changes = append(changes, Change{
			point: point, id: id, Point: notation(id, &point.Place),
			Old: point.Old, New: point.New, Removed: point.Removed,
		})
	}

	if diff.Document {
		changes = append(changes, Change{id: id, Point: id})
	}

	return changes, nil
}

// Changes returns the changes in the order of the new version. The one of the
// whole document is the last. Without one of the versions there are none.
func (c *Criteria) Changes() []Change {
	if c == nil {
		return nil
	}

	return c.changes
}

// Affects tells whether the reference has to be checked after the change. A
// reference with a problem of form is not affected by anything.
func (c Change) Affects(ref reference.Reference) bool {
	if ref.ID != c.id || ref.Problem != reference.None {
		return false
	}

	if ref.Place == nil || c.point == nil {
		return ref.Place == nil && c.point == nil
	}

	return c.point.Affects(*ref.Place)
}

// RowNames returns the names of the rows of a section in both versions. With
// the old names a reference to a removed row is not taken for one to a row with
// a shorter name. Another document has no names.
func (c *Criteria) RowNames(id, section string) []string {
	if c == nil || id != c.id() {
		return nil
	}

	var names []string

	for _, doc := range []*design.Document{c.before, c.after} {
		// The errors are a nil document and an empty section: no names.
		if found, err := doc.RowNames(section); err == nil {
			names = append(names, found...)
		}
	}

	return names
}

// id returns the identifier of the document.
func (c *Criteria) id() string {
	if c.after != nil {
		return c.after.ID()
	}

	return c.before.ID()
}
