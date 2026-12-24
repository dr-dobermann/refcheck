package design

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Change is a point whose own text differs in two versions of a document, or
// that only the old one has.
type Change struct {
	// Old and New are the own texts. New is empty for a removed point.
	Old, New string
	// within are the sections around the point in either version.
	within []string
	Place  Place
	// Removed tells that only the old version has the point.
	Removed bool
}

// Affects tells whether a reference to the place has to be checked: it names
// the point or a section around it.
func (c Change) Affects(place Place) bool {
	return place.used() == c.Place || place.Kind == KindSection && slices.Contains(c.within, place.Section)
}

// used returns the place with only the fields that its kind uses.
func (p Place) used() Place {
	switch p.Kind {
	case KindItem:
		return Place{Kind: p.Kind, Section: p.Section, Item: p.Item}
	case KindRow:
		return Place{Kind: p.Kind, Section: p.Section, Row: p.Row}
	default:
		return Place{Kind: p.Kind, Section: p.Section}
	}
}

// Difference is the result of a comparison.
type Difference struct {
	// Changes are the changed and the removed points in the order of the new
	// version. A removed point stands after the one before it in the old one.
	Changes []Change
	// Document tells that a reference to the whole document has to be checked:
	// there are changes, or the new version has a new point.
	Document bool
}

// version is a version after an identifier (SRD-001, §3.3, items 1 and 3).
var version = regexp.MustCompile(`((?:^|[^\pL\p{Nd}_-])` + IDPattern + `)` +
	`(?:,?\s*\(` + number + `\)|,?\s*\(` + number + `|(?:,\s*|\s+)` + number + `)`)

// number is a version without the text around it.
const number = `v\.?\d+(?:\.\d+)*`

// Compare compares the points of two versions of a document (SRD-001, §3.4).
func Compare(before, after *Document) (Difference, error) {
	switch {
	case before.ID() == "":
		return Difference{}, errors.New("Compare: no old version")
	case after.ID() == "":
		return Difference{}, errors.New("Compare: no new version")
	case before.id != after.id:
		return Difference{}, fmt.Errorf("Compare: the old version is %s, the new one is %s", before.id, after.id)
	}

	var diff Difference

	was, is := before.byPlace(), after.byPlace()

	// removed are the removed points by the last point before them that the new
	// version has. The empty place stands for the start of the document.
	removed := map[Place][]Change{}
	last := Place{}

	for _, p := range before.points {
		switch {
		case is[p.place] != nil:
			last = p.place
		case after.match(p.place) == Missing:
			removed[last] = append(removed[last],
				Change{Place: p.place, Old: shown(p), within: p.within, Removed: true})
		}
	}

	diff.Changes = append(diff.Changes, removed[Place{}]...)

	for _, to := range after.points {
		from := was[to.place]

		switch {
		case from == nil:
			// A new item or row has changed its section too.
			diff.Document = diff.Document || before.match(to.place) == Missing
		case compared(from) != compared(to):
			diff.Changes = append(diff.Changes, Change{
				Place: to.place, Old: shown(from), New: shown(to),
				within: append(slices.Clone(from.within), to.within...),
			})
		}

		diff.Changes = append(diff.Changes, removed[to.place]...)
	}

	diff.Document = diff.Document || len(diff.Changes) > 0

	return diff, nil
}

// byPlace returns the points of the document by their places.
func (d *Document) byPlace() map[Place]*point {
	points := make(map[Place]*point, len(d.points))
	for _, p := range d.points {
		points[p.place] = p
	}

	return points
}

// match returns what Find does. Find refuses only an invalid place, and those of
// the parser are valid: a section and a row have names, an item has a number.
func (d *Document) match(place Place) Match {
	match, _ := d.Find(place)

	return match
}

// shown returns the own text for a reader, without empty lines around it.
func shown(p *point) string {
	return strings.TrimRight(strings.TrimLeft(p.text.String(), "\r\n"), " \t\r\n")
}

// compared returns the own text without what is no change of a rule.
func compared(p *point) string {
	return strings.Join(strings.FieldsFunc(version.ReplaceAllString(p.key.String(), "$1"), isBreak), " ")
}

// isBreak tells a space or a line break from other characters.
func isBreak(r rune) bool {
	return isSpace(r) || r == '\r' || r == '\n'
}
