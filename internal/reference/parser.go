package reference

import (
	"math"
	"strconv"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// parser reads one reference by the grammar of SRD-001, §3.3.
type parser struct {
	rows  RowNames
	id    string
	found []Reference
	// at is the end of the text that belongs to the reference.
	at   cursor
	line int
	// done tells that nothing more can belong to the reference.
	done bool
}

// parse reads the reference after its identifier.
func (p *parser) parse() {
	if p.version() || p.missingComma() {
		return
	}

	next, ok := p.at.literal(",")
	if ok {
		next, _ = next.spaces()
		ok = p.place(next)
	}

	if !ok {
		p.add(nil)

		return
	}

	for more := true; more; {
		more = !p.done && p.nextPlace()
	}
}

// add adds a reference to the place, or to the document if the place is nil.
func (p *parser) add(place *design.Place) {
	p.found = append(p.found, Reference{ID: p.id, Line: p.line, Place: place})
}

// fail replaces everything found in the reference with the problem.
func (p *parser) fail(problem Problem, place *design.Place) {
	p.done = true
	p.found = []Reference{
		{ID: p.id, Line: p.line, Place: place, Problem: problem},
	}
}

// version reports a version right after the identifier.
func (p *parser) version() bool {
	next, _ := p.at.literal(",")
	next, _ = next.spaces()
	next, _ = next.literal("(")

	next, ok := next.literal("v")
	if !ok {
		return false
	}

	next, _ = next.literal(".")
	if _, ok = next.digits(); !ok || next.bare {
		return false
	}

	p.fail(Version, nil)

	return true
}

// missingComma reports a section right after the identifier. The section sign
// is enough: without a number it is an unfinished place, not an explanation.
func (p *parser) missingComma() bool {
	next, _ := p.at.spaces()

	end, ok := next.sign()
	if !ok {
		_, end, ok = section(next)
	}

	if !ok || end.bare {
		return false
	}

	p.fail(MissingComma, nil)

	return true
}

// nextPlace reads a separator and the place after it.
func (p *parser) nextPlace() bool {
	for _, separator := range []string{",", ";"} {
		if next, ok := p.at.literal(separator); ok {
			next, _ = next.spaces()
			if p.place(next) {
				return true
			}
		}
	}

	next, ok := and(p.at)

	return ok && p.place(next)
}

// place reads a section and the items or the row after it.
func (p *parser) place(c cursor) bool {
	number, end, ok := section(c)
	if !ok {
		return false
	}

	p.at = end
	place := design.Place{Kind: design.KindSection, Section: number}

	if isRange(end) {
		p.fail(Range, &place)

		return true
	}

	if next, comma := end.literal(","); comma {
		next, _ = next.spaces()
		if p.items(next, number) || p.row(next, number) {
			return true
		}
	}

	p.add(&place)

	return true
}

// items reads the items of a section: "item 1", "items 1, 2 and 3".
func (p *parser) items(c cursor, number string) bool {
	next, many := c.literal("items")
	if !many {
		var ok bool
		if next, ok = c.literal("item"); !ok {
			return false
		}
	}

	next, ok := next.spaces()
	if !ok || !p.item(next, number) {
		return false
	}

	// complete tells that the list takes no more numbers: it has one after the
	// word "item" and ends with the one after "and".
	for complete := !many; !p.done; {
		next, last, more := nextItem(p.at)
		if !more {
			break
		}

		if complete {
			// After a break without a marker the digit may be code.
			if !next.bare {
				p.fail(ItemList, p.found[len(p.found)-1].Place)
			}

			break
		}

		p.item(next, number)
		complete = last
	}

	return true
}

// item reads the number of an item.
func (p *parser) item(c cursor, number string) bool {
	end, ok := c.digits()
	if !ok {
		return false
	}

	// No list has so many items: a number out of range names a missing one.
	item, err := strconv.Atoi(string(c.src[c.pos:end.pos]))
	if err != nil {
		item = math.MaxInt
	}

	p.at = end
	place := design.Place{Kind: design.KindItem, Section: number, Item: item}

	if isRange(end) {
		p.fail(Range, &place)
	} else {
		p.add(&place)
	}

	return true
}

// row reads the name of a row: the longest name of the section that stands
// after the word "row".
func (p *parser) row(c cursor, number string) bool {
	word, ok := c.literal("row")
	if !ok {
		return false
	}

	start, ok := word.spaces()
	if !ok {
		return false
	}

	place := design.Place{Kind: design.KindRow, Section: number}
	p.at = word

	for _, name := range p.rows(p.id, number) {
		end, match := rowName(start, name)
		if match && len(name) > len(place.Row) {
			place.Row = name
			p.at = end
		}
	}

	p.add(&place)

	if place.Row == "" {
		p.found[len(p.found)-1].RowText = string(word.line())
		p.done = true
	}

	return true
}

// rowName reads the name of a row. A space of the name matches any spaces of
// the text, a line break included.
func rowName(c cursor, name string) (cursor, bool) {
	for _, r := range name {
		var ok bool

		switch r {
		case ' ':
			c, ok = c.spaces()
		case '§':
			c, ok = c.sign()
		default:
			c, ok = c.literal(string(r))
		}

		if !ok {
			return c, false
		}
	}

	return c, !c.atWord()
}

// section reads a section and returns its number without the sign.
func section(c cursor) (string, cursor, bool) {
	if start, ok := c.sign(); ok {
		end, digits := start.digits()
		if !digits {
			return "", c, false
		}

		end = end.parts()

		return string(c.src[start.pos:end.pos]), end, true
	}

	word, ok := c.literal("Appendix")
	if !ok {
		return "", c, false
	}

	letter, ok := word.spaces()
	if !ok || len(letter.rest()) == 0 ||
		letter.rest()[0] < 'A' || letter.rest()[0] > 'Z' ||
		letter.move(1).atWord() {
		return "", c, false
	}

	end := letter.move(1).parts()

	return "Appendix " + string(c.src[letter.pos:end.pos]), end, true
}

// nextItem reads the separator before one more number of an item. The number
// after "and" is the last one of the list.
func nextItem(c cursor) (next cursor, last, ok bool) {
	if next, ok = c.literal(","); ok {
		next, _ = next.spaces()
		if _, ok = next.digits(); ok {
			return next, false, true
		}
	}

	if next, ok = and(c); ok {
		_, ok = next.digits()
	}

	return next, true, ok
}

// and reads the word "and" with the spaces around it and an optional comma
// before it.
func and(c cursor) (cursor, bool) {
	next, _ := c.literal(",")

	next, ok := next.spaces()
	if !ok {
		return c, false
	}

	if next, ok = next.literal("and"); !ok {
		return c, false
	}

	return next.spaces()
}

// isRange tells whether a dash and a number follow a section or an item. With
// spaces around the dash the number needs the sign "§": in "§3 - 4 attempts"
// the text after the dash is an explanation.
func isRange(c cursor) bool {
	dash := c.blanks()

	next, ok := dash.literal("-")
	if !ok {
		if next, ok = dash.literal("–"); !ok {
			return false
		}
	}

	number := next.blanks()
	spaced := dash.pos > c.pos || number.pos > next.pos

	number, signed := number.sign()
	_, ok = number.digits()

	return ok && (signed || !spaced) && !c.bare
}
