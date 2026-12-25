package check

import (
	"slices"
	"strings"
	"sync"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/godecl"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// checker collects the report.
type checker struct {
	Versions
	report Report
	// groups has one group for every change, and one more, the last, if a
	// reference to the whole document is affected.
	groups  []Group
	changes []design.Change
}

// compare finds what the document has changed.
func (c *checker) compare() error {
	diff, err := design.Compare(c.Old, c.New)
	if err != nil {
		return err
	}

	c.changes = diff.Changes

	for i := range c.changes {
		change := &c.changes[i]
		c.groups = append(c.groups, Group{
			Point: notation(c.id(), &change.Place), Removed: change.Removed,
			Old: change.Old, New: change.New,
		})
	}

	if diff.Document {
		c.groups = append(c.groups, Group{Point: c.id()})
	}

	return nil
}

// check adds the references of one file to the report.
func (c *checker) check(file File) error {
	refs, err := reference.Find(file.Content, c.rowNames)
	if err != nil {
		return err
	}

	refs = slices.DeleteFunc(refs, func(r reference.Reference) bool { return r.ID != c.id() })

	for _, ref := range refs {
		message, err := c.message(ref)
		if err != nil {
			return err
		}

		if message != "" {
			c.report.Problems = append(c.report.Problems,
				Problem{Path: file.Path, Line: ref.Line, Message: message})
		}
	}

	return c.addAffected(file, refs)
}

// addAffected adds the references of one file to the groups that affect them. A
// group gets every line once.
func (c *checker) addAffected(file File, refs []reference.Reference) error {
	name := declarationNames(file)

	for i := range c.groups {
		last := 0

		for _, ref := range refs {
			if ref.Line == last || !c.affected(i, ref) {
				continue
			}

			last = ref.Line

			declaration, err := name(ref.Line)
			if err != nil {
				return err
			}

			c.groups[i].References = append(c.groups[i].References,
				Reference{Path: file.Path, Line: ref.Line, Declaration: declaration})
		}
	}

	return nil
}

// declarationNames returns a function that names the declaration at a line of
// the file. Go files are parsed at its first call, other files have no names.
func declarationNames(file File) func(line int) (string, error) {
	if !strings.HasSuffix(file.Path, ".go") {
		return func(int) (string, error) { return "", nil }
	}

	parse := sync.OnceValue(func() *godecl.File { return godecl.Parse(file.Content) })

	return func(line int) (string, error) { return parse().Name(line) }
}

// affected tells whether the reference belongs to the group.
func (c *checker) affected(group int, ref reference.Reference) bool {
	if ref.Problem != reference.None {
		return false
	}

	if ref.Place == nil {
		return group == len(c.changes)
	}

	return group < len(c.changes) && c.changes[group].Affects(*ref.Place)
}
