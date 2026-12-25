package design

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
)

// piece is a part of the text of a document: a block, an item or a row.
type piece struct {
	// place is what the piece names, or nil. Whether it is a point is known
	// only at the end of the document: a number may be repeated.
	place *Place
	// text is the source, and key is the source without the lines under the
	// headers of tables: their dashes follow the width of the columns.
	text, key string
	// within are the numbers of the sections around the piece, the innermost
	// last.
	within []string
}

// point is a point with its own text (SRD-001, §3.4).
type point struct {
	// text is shown to a reader, and key is compared.
	text, key strings.Builder
	// within are the sections around the point, the innermost last.
	within []string
	place  Place
}

// itemNumber is the number at the start of the source of an item.
var itemNumber = regexp.MustCompile(`^\s*\d+[.)][ \t]*`)

// addText adds the source of a node, up to the start of the next one.
func (p *parser) addText(node ast.Node, place *Place) {
	within := make([]string, len(p.open))
	for i, s := range p.open {
		within[i] = s.number
	}

	from, to := node.Pos(), p.end(node)
	added := piece{place: place, text: string(p.src[from:to]), within: within}

	// The walk has no errors: its function returns none.
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && n.Kind() == east.KindTableHeader {
			line := p.nextLine(n.Pos())
			added.key += string(p.src[from:line])
			from = p.nextLine(line)
		}

		return ast.WalkContinue, nil
	})

	added.key += string(p.src[from:to])
	p.pieces = append(p.pieces, added)
}

// nextLine returns the position of the line after the given position.
func (p *parser) nextLine(pos int) int {
	if i := bytes.IndexByte(p.src[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}

	return len(p.src)
}

// end returns the position where the next node begins.
func (p *parser) end(node ast.Node) int {
	for ; node != nil; node = node.Parent() {
		if next := node.NextSibling(); next != nil {
			return next.Pos()
		}
	}

	return len(p.src)
}

// points divides the text among the points. What is not a point belongs to the
// innermost section around it that can be named.
func (p *parser) points() []*point {
	var points []*point

	sections := map[string]*point{}

	for _, piece := range p.pieces {
		var within []string

		for _, number := range piece.within {
			if sections[number] != nil {
				within = append(within, number)
			}
		}

		if piece.place != nil && p.doc.match(*piece.place) == Unique {
			added := &point{place: *piece.place, within: within}

			if added.place.Kind == KindItem {
				piece.text = itemNumber.ReplaceAllString(piece.text, "")
				piece.key = itemNumber.ReplaceAllString(piece.key, "")
			}

			added.add(piece)
			points = append(points, added)

			// The section around the point has only its name. For the comparison
			// it differs from the same words in the text.
			piece.text = "[" + added.place.inSection() + "]\n"
			piece.key = "\x00" + piece.text

			if added.place.Kind == KindSection {
				sections[added.place.Section] = added
			}
		}

		if len(within) > 0 {
			sections[within[len(within)-1]].add(piece)
		}
	}

	return points
}

// add adds the text of the piece.
func (p *point) add(from piece) {
	p.text.WriteString(from.text)
	p.key.WriteString(from.key)
}
