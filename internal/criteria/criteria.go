// Package criteria tells what to look for in files: which references to one
// design document are wrong, and which changes of the document affect a
// reference (SRD-001, FR-6, FR-7). It knows nothing of the files.
package criteria

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// Criteria are derived from the versions of one document. No check changes
// them.
type Criteria struct {
	// before and after are the versions. One of them may be nil.
	before, after *design.Document
	forms         *design.Forms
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
// version. The forms hold for both versions and for the references.
func Read(oldPath, newPath string, forms *design.Forms) (*Criteria, error) {
	if oldPath == "" && newPath == "" {
		return nil, errors.New("Read: neither an old nor a new version")
	}

	if forms == nil {
		return nil, errors.New("Read: nil forms")
	}

	before, err := readDocument(oldPath, forms)
	if err != nil {
		return nil, err
	}

	after, err := readDocument(newPath, forms)
	if err != nil {
		return nil, err
	}

	if before == nil || after == nil {
		return &Criteria{before: before, after: after, forms: forms}, nil
	}

	if before.ID() != after.ID() {
		return nil, fmt.Errorf("two different documents: %s is %s, %s is %s",
			oldPath, before.ID(), newPath, after.ID())
	}

	changes, err := compare(before, after)
	if err != nil {
		return nil, err
	}

	return &Criteria{before: before, after: after, forms: forms, changes: changes}, nil
}

// readDocument reads a version of the document. It returns nil if the path is
// empty.
func readDocument(path string, forms *design.Forms) (*design.Document, error) {
	if path == "" {
		return nil, nil
	}

	content, err := os.ReadFile(path) //nolint:gosec // The user names the file.
	if err != nil {
		return nil, err
	}

	doc, err := design.Parse(content, forms)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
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

// References returns the references in the text of a file, to this document and
// to others. Empty text is valid. If the text is the new version itself, which
// own tells, the identifier of its title is no reference (SRD-003, §3.4).
func (c *Criteria) References(src []byte, own bool) ([]reference.Reference, error) {
	if c == nil {
		return nil, errors.New("Criteria.References: nil criteria")
	}

	refs, err := reference.Find(src, c.forms, c.RowNames)
	if err != nil || !own {
		return refs, err
	}

	title := slices.IndexFunc(refs, func(ref reference.Reference) bool {
		return ref.Line == c.after.TitleLine()
	})
	if title < 0 {
		return refs, nil
	}

	return slices.Delete(refs, title, title+1), nil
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
// reference with a problem of form is not affected by anything, and neither is
// the name of the document in its own text (SRD-003, §3.4): own tells that
// the reference stands in the new version itself.
func (c Change) Affects(ref reference.Reference, own bool) bool {
	if ref.ID != c.id || ref.Problem != reference.None {
		return false
	}

	if ref.Place == nil || c.point == nil {
		return ref.Place == nil && c.point == nil && !own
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
