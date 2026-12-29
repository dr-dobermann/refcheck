package criteria

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// List collects the references to the points of a scope and tells which points
// have none (SRD-003, §3.5).
type List struct {
	referred map[design.Place]bool
	id       string
	points   []design.Listed
}

// List returns the list of a scope of the new version, without any reference
// yet. The error tells that the section of the scope cannot be named or that the
// scope is empty.
func (c *Criteria) List(scope design.Scope) (*List, error) {
	if c == nil {
		return nil, errors.New("Criteria.List: nil criteria")
	}

	if c.after == nil {
		return nil, errors.New("Criteria.List: no new version")
	}

	if section := scope.Section(); section != nil {
		text, err := c.resolve(*section)
		if err != nil {
			return nil, err
		}

		if text != "" {
			return nil, errors.New(text)
		}
	}

	points, err := c.after.List(scope)
	if err != nil {
		return nil, fmt.Errorf("Criteria.List: %w", err)
	}

	if len(points) == 0 {
		return nil, fmt.Errorf("nothing to list in %s: %s", c.id(), scope)
	}

	return &List{referred: map[design.Place]bool{}, id: c.id(), points: points}, nil
}

// Add takes the references of a file. A nil list takes nothing.
func (l *List) Add(refs []reference.Reference) {
	if l == nil {
		return
	}

	for _, ref := range refs {
		if ref.ID == l.id && ref.Problem == reference.None && ref.Place != nil {
			l.referred[*ref.Place] = true
		}
	}
}

// String returns a line for every point without a reference and an empty line
// after them. If there are none, and for a nil list, the text is empty.
func (l *List) String() string {
	if l == nil {
		return ""
	}

	var b strings.Builder

	for _, point := range l.points {
		// A reference to what cannot be named is wrong and does not count.
		if l.referred[point.Place] && !point.Ambiguous {
			continue
		}

		text := "no reference"
		if point.Ambiguous {
			text = ambiguous[point.Place.Kind]
		}

		b.WriteString(notation(l.id, &point.Place) + ": " + text + "\n")
	}

	if b.Len() > 0 {
		b.WriteByte('\n')
	}

	return b.String()
}
