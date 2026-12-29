package design

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// scopeKinds are the kinds of points that a scope can name (SRD-003, §3.5).
var scopeKinds = map[string][]Kind{
	"sections": {KindSection},
	"items":    {KindItem},
	"rows":     {KindRow},
	"points":   {KindSection, KindItem, KindRow},
}

// Scope is a kind of points of a document, in one section or in all of it.
type Scope struct {
	text, section string
	kinds         []Kind
}

// Listed is a point of a scope, or what would be one if it could be named.
type Listed struct {
	Place     Place
	Ambiguous bool
}

// location is a section, an item or a row, whether it can be named or not.
type location struct {
	// within are the numbers of the sections around it.
	within []string
	place  Place
}

// ParseScope reads a scope: "§1, rows" or "points".
func ParseScope(text string, forms *Forms) (Scope, error) {
	if forms == nil {
		return Scope{}, errors.New("ParseScope: nil forms")
	}

	scope := Scope{text: text}
	kind := text

	if comma := strings.LastIndexByte(text, ','); comma >= 0 {
		scope.section = forms.sectionNumber(strings.TrimRight(text[:comma], " "))
		if scope.section == "" {
			return Scope{}, fmt.Errorf("ParseScope: invalid scope %q: no section before the comma", text)
		}

		kind = strings.TrimLeft(text[comma+1:], " ")
	}

	scope.kinds = scopeKinds[kind]
	if scope.kinds == nil {
		return Scope{}, fmt.Errorf("ParseScope: invalid scope %q: the kind is not sections, items, rows or points", text)
	}

	return scope, nil
}

// String returns the scope as it was given.
func (s Scope) String() string {
	return s.text
}

// Section returns the place of the section, or nil if the scope is the whole
// document.
func (s Scope) Section() *Place {
	if s.section == "" {
		return nil
	}

	return &Place{Kind: KindSection, Section: s.section}
}

// List returns the points of a scope in document order. What cannot be named is
// there once, at its first place in the scope: a section for every kind, since
// it stands for its items and rows too.
func (d *Document) List(scope Scope) ([]Listed, error) {
	if d == nil {
		return nil, errors.New("Document.List: nil document")
	}

	if len(scope.kinds) == 0 {
		return nil, errors.New("Document.List: empty scope")
	}

	var list []Listed

	seen := map[Place]bool{}

	for _, at := range d.locations {
		if scope.section != "" && !slices.Contains(at.within, scope.section) {
			continue
		}

		section := at.place.Kind == KindSection
		repeated := d.sections[at.place.Section].count > 1

		if seen[at.place] || repeated && !section || !repeated && !slices.Contains(scope.kinds, at.place.Kind) {
			continue
		}

		seen[at.place] = true
		list = append(list, Listed{Place: at.place, Ambiguous: d.match(at.place) == Ambiguous})
	}

	return list, nil
}
