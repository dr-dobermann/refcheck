package check

import (
	"strings"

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

	// declarations are read when the first name is needed.
	var declarations *godecl.File

	// last are the lines of this file that the groups got last.
	last := make([]int, len(c.groups))

	for _, ref := range refs {
		if ref.ID != c.id() {
			continue
		}

		message, err := c.message(ref)
		if err != nil {
			return err
		}

		if message != "" {
			c.report.Problems = append(c.report.Problems,
				Problem{Path: file.Path, Line: ref.Line, Message: message})
		}

		for i := range c.groups {
			if last[i] == ref.Line || !c.affected(i, ref) {
				continue
			}

			last[i] = ref.Line
			found := Reference{Path: file.Path, Line: ref.Line}

			if strings.HasSuffix(file.Path, ".go") {
				if declarations == nil {
					declarations = godecl.Parse(file.Content)
				}

				if found.Declaration, err = declarations.Name(ref.Line); err != nil {
					return err
				}
			}

			c.groups[i].References = append(c.groups[i].References, found)
		}
	}

	return nil
}

// affected tells whether the reference belongs to the group.
func (c *checker) affected(group int, ref reference.Reference) bool {
	switch {
	case ref.Problem != reference.None:
		return false
	case ref.Place == nil:
		return group == len(c.changes)
	default:
		return group < len(c.changes) && c.changes[group].Affects(*ref.Place)
	}
}
