package design

import (
	"bytes"
	"errors"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// titleMarks are the marks of Markdown that can stand before the identifier in
// the title. After "_" no reference is found, so it is not one of them.
const titleMarks = "*`["

// Parse reads the points of a Markdown file. It returns ErrNotDocument if the
// first heading has no identifier with a colon. Empty content is valid and is not
// a document.
func Parse(src []byte, forms *Forms) (*Document, error) {
	if forms == nil {
		return nil, errors.New("Parse: nil forms")
	}

	root := goldmark.New(goldmark.WithExtensions(extension.Table)).
		Parser().Parse(text.NewReader(src))

	node := root.FirstChild()
	for node != nil && node.Kind() != ast.KindHeading {
		node = node.NextSibling()
	}

	if node == nil {
		return nil, ErrNotDocument
	}

	id := forms.titleID(rendered(node, src))
	if id == "" {
		return nil, ErrNotDocument
	}

	// A heading with an identifier has at least one line. If the source does not
	// start with the identifier as it is rendered ("ADR\-1"), no reference is found
	// there, and the first one of the line is a real one.
	// The form of an identifier may start with a mark itself ("*1").
	titleLine := 0
	start := node.Lines().At(0).Start

	if title := src[start:]; bytes.HasPrefix(title, []byte(id)) ||
		bytes.HasPrefix(bytes.TrimLeft(title, titleMarks), []byte(id)) {
		titleLine = 1 + bytes.Count(src[:start], []byte("\n"))
	}

	p := parser{
		src: src,
		doc: &Document{id: id, titleLine: titleLine, forms: forms, sections: map[string]*section{}},
	}

	// Only children of the root are points: a list or a table inside another
	// block belongs to that block.
	for node = node.NextSibling(); node != nil; node = node.NextSibling() {
		p.add(node)
	}

	p.doc.points = p.points()

	for _, piece := range p.pieces {
		if piece.place != nil {
			p.doc.locations = append(p.doc.locations, location{place: *piece.place, within: piece.within})
		}
	}

	return p.doc, nil
}

// parser collects the points of a document.
type parser struct {
	doc *Document
	// open are the sections around the current node, the innermost last.
	open []openSection
	// pieces are the parts of the text in document order.
	pieces []piece
	src    []byte
}

// openSection is a section that no heading has ended yet.
type openSection struct {
	section *section
	number  string
	level   int
}

// add takes the points and the text of one block of the document.
func (p *parser) add(node ast.Node) {
	switch n := node.(type) {
	case *ast.Heading:
		p.addHeading(n)
	case *ast.List:
		p.addItems(n)
	case *east.Table:
		p.addRows(n)
	default:
		p.addText(node, nil)
	}
}

// addHeading ends the sections of the same and of lower levels and opens a
// section if the heading has a number.
func (p *parser) addHeading(heading *ast.Heading) {
	for len(p.open) > 0 && p.open[len(p.open)-1].level >= heading.Level {
		p.open = p.open[:len(p.open)-1]
	}

	number := p.doc.forms.headingNumber(rendered(heading, p.src))
	if number == "" {
		p.addText(heading, nil)

		return
	}

	s, ok := p.doc.sections[number]
	if !ok {
		s = &section{items: map[int]int{}, rows: map[string]int{}}
		p.doc.sections[number] = s
	}

	s.count++

	p.addText(heading, &Place{Kind: KindSection, Section: number})
	p.open = append(p.open, openSection{section: s, number: number, level: heading.Level})
}

// addItems takes the items of a numbered list. Their numbers are those of the
// rendered document: only the first number of the source counts.
func (p *parser) addItems(list *ast.List) {
	s := p.current()
	if s == nil || !list.IsOrdered() {
		p.addText(list, nil)

		return
	}

	number := list.Start

	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		s.items[number]++
		p.addText(item, &Place{Kind: KindItem, Section: p.number(), Item: number})

		number++
	}
}

// addRows takes the rows of the body of a table that have a name.
func (p *parser) addRows(table *east.Table) {
	s := p.current()
	if s == nil {
		p.addText(table, nil)

		return
	}

	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		name := ""
		if row.Kind() == east.KindTableRow {
			name = rendered(row.FirstChild(), p.src)
		}

		if name == "" {
			p.addText(row, nil)

			continue
		}

		p.addText(row, &Place{Kind: KindRow, Section: p.number(), Row: name})

		if s.rows[name] == 0 {
			s.rowNames = append(s.rowNames, name)
		}

		s.rows[name]++
	}
}

// current returns the innermost section around the current node, or nil.
func (p *parser) current() *section {
	if len(p.open) == 0 {
		return nil
	}

	return p.open[len(p.open)-1].section
}

// number returns the number of the innermost section around the current node.
func (p *parser) number() string {
	return p.open[len(p.open)-1].number
}
