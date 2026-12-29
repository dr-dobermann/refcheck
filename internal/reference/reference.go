// Package reference finds references to design documents in the text of code
// files (SRD-001, §3.3; SRD-002, §3.3).
package reference

import (
	"bytes"
	"errors"
	"unicode/utf8"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// Problem is a problem of the form of a reference.
type Problem int

// Problems of form (SRD-001, §3.3, item 3; SRD-002, §3.3).
const (
	// None means that the reference is well-formed.
	None Problem = iota
	// Version means that the reference names a version of the document.
	Version
	// Range means that the reference names a range of points.
	Range
	// ItemList means that a number follows a complete list of items: the one
	// after the word "item" or the last one of "items".
	ItemList
	// MissingComma means that no comma stands between the identifier and the
	// place.
	MissingComma
	// Attached means that a letter, a digit or "_" stands right after the number
	// of a section or an item.
	Attached
	// NestedItem means that the reference names an item inside another one.
	NestedItem
	// Slash means that a slash stands between two points.
	Slash
	// NoNumber means that no section number follows the sign "§".
	NoNumber
	// NoSection means that an item or a row has no section right before it.
	NoSection
	// NoLetter means that a number instead of a letter follows "Appendix".
	NoLetter
)

// Reference is a mention of a document or of one point of it.
type Reference struct {
	// Place is the point, or nil if the reference names the whole document. A
	// reference with a problem has the place at which the problem stands, or the
	// last one before it.
	Place *design.Place
	// ID is the identifier of the document.
	ID string
	// RowText is the text after the word "row" if it starts with no name of a
	// row of the section. Place then has the kind of a row and an empty name.
	RowText string
	// Line is the line of the identifier, from 1.
	Line int
	// Problem is the problem of form. Such a reference is not to be resolved.
	Problem Problem
}

// RowNames returns the names of the rows of a section of a document. It
// returns none if the document or the section is unknown or ambiguous.
type RowNames func(id, section string) []string

// Find returns the references of a file in the order of the text. A reference
// that names several points gives one element for each of them; a reference
// with a problem of form gives one element. Empty content is valid.
func Find(src []byte, forms *design.Forms, rows RowNames) ([]Reference, error) {
	if forms == nil {
		return nil, errors.New("Find: nil forms")
	}

	if rows == nil {
		return nil, errors.New("Find: nil rows")
	}

	var found []Reference

	line, counted := 1, 0

	for pos := 0; ; {
		start, end, ok := forms.NextID(src, pos)
		if !ok {
			return found, nil
		}

		if !standsAlone(src, start, end) {
			// Another identifier may start inside the text, as git finds it too.
			pos = nextStart(src, start)

			continue
		}

		line += bytes.Count(src[counted:start], []byte("\n"))
		counted = start

		p := parser{
			forms: forms,
			rows:  rows,
			id:    string(src[start:end]),
			line:  line,
			at:    cursor{src: src, pos: end},
		}
		p.parse()

		found = append(found, p.found...)
		// An identifier inside the reference, such as one in the name of a row,
		// starts no other.
		pos = p.at.pos
	}
}

// nextStart returns the first position after start where an identifier may stand:
// not inside a character and not right after one that continues a name.
func nextStart(src []byte, start int) int {
	for start < len(src) {
		r, size := utf8.DecodeRune(src[start:])
		start += size

		if !inName(r) {
			break
		}
	}

	return start
}

// standsAlone tells whether the text between start and end is not a part of a
// longer name, such as the name of a file.
func standsAlone(src []byte, start, end int) bool {
	before, _ := utf8.DecodeLastRune(src[:start])
	after, _ := utf8.DecodeRune(src[end:])

	return !inName(before) && !inName(after)
}

// inName tells whether the character continues a name.
func inName(r rune) bool {
	return isWord(r) || r == '-' || r == '_'
}
