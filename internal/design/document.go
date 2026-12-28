// Package design is the model of a design document: its identifier and the
// points that a reference can name (SAD-001, §3.1).
package design

import (
	"errors"
	"fmt"
	"slices"
)

// Match is the result of a search for a place.
type Match int

// Results of a search.
const (
	// Missing means that the document has no such point.
	Missing Match = iota
	// Unique means that the place names exactly one point.
	Unique
	// Ambiguous means that several points share the number or the name.
	Ambiguous
)

// Document is a parsed design document.
type Document struct {
	sections map[string]*section
	// forms are those that the document was read with.
	forms *Forms
	id    string
	// points are the points that can be named, in document order.
	points []*point
	// locations are all sections, items and rows, in document order.
	locations []location
	// titleLine is the line of the identifier in the title, from 1, or 0 if the
	// source writes the identifier in another way than it is rendered.
	titleLine int
}

// section holds the points of the sections with one number. If count is more
// than 1, the points of all of them are mixed and none can be named.
type section struct {
	items    map[int]int
	rows     map[string]int
	rowNames []string
	count    int
}

// ID returns the identifier of the document: "SAD-001". A nil document has
// an empty one.
func (d *Document) ID() string {
	if d == nil {
		return ""
	}

	return d.id
}

// TitleLine returns the line of the title that has the identifier, from 1. It is
// 0 for a nil document and for a title that does not start with the identifier as
// it is rendered: "ADR\-1: A".
func (d *Document) TitleLine() int {
	if d == nil {
		return 0
	}

	return d.titleLine
}

// Find tells whether the place names a point of the document. Every place in
// a section with a repeated number is ambiguous.
func (d *Document) Find(p Place) (Match, error) {
	if d == nil {
		return Missing, errors.New("Document.Find: nil document")
	}

	if err := p.validate(); err != nil {
		return Missing, fmt.Errorf("Document.Find: invalid place: %w", err)
	}

	s, ok := d.sections[p.Section]
	if !ok {
		return Missing, nil
	}

	if s.count > 1 {
		return Ambiguous, nil
	}

	switch p.Kind {
	case KindItem:
		return matchOf(s.items[p.Item]), nil
	case KindRow:
		return matchOf(s.rows[p.Row]), nil
	default:
		return Unique, nil
	}
}

// RowNames returns the different row names of a section in document order. A
// section that is unknown or has a repeated number has none.
func (d *Document) RowNames(section string) ([]string, error) {
	if d == nil {
		return nil, errors.New("Document.RowNames: nil document")
	}

	if section == "" {
		return nil, errors.New("Document.RowNames: empty section")
	}

	s, ok := d.sections[section]
	if !ok || s.count > 1 {
		return nil, nil
	}

	return slices.Clone(s.rowNames), nil
}

// matchOf converts the number of points with one name to the result.
func matchOf(count int) Match {
	return Match(min(count, int(Ambiguous)))
}
