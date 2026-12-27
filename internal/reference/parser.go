package reference

import (
	"bytes"
	"math"
	"strconv"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// parser reads one reference by the grammar of SRD-001, §3.3, as SRD-002, §3.3
// changes it.
type parser struct {
	forms *design.Forms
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
		_, end, ok = p.section(next)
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

// place reads a section and the items or the row after it. It is called where a
// point may stand, so a point without its section is a problem.
func (p *parser) place(c cursor) bool {
	number, end, ok := p.section(c)
	if !ok {
		return p.unfinished(c)
	}

	p.at = end
	place := design.Place{Kind: design.KindSection, Section: number}

	if problem := p.problemAfter(end); problem != None {
		p.fail(problem, &place)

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

// unfinished reports a sign without a number, and an item or a row without a
// section. After a break without a marker the text may be code.
func (p *parser) unfinished(c cursor) bool {
	if c.bare {
		return false
	}

	problem := NoSection
	if _, ok := c.sign(); ok {
		problem = NoNumber
	} else if !atInner(c) {
		return false
	}

	var last *design.Place
	if len(p.found) > 0 {
		last = p.found[len(p.found)-1].Place
	}

	p.fail(problem, last)

	return true
}

// problemAfter returns the problem that stands right after a section or an item.
func (p *parser) problemAfter(c cursor) Problem {
	switch {
	case c.attached():
		return Attached
	case p.isRange(c):
		return Range
	case p.isSlash(c):
		return Slash
	default:
		return None
	}
}

// problemAfterRow returns the problem that stands right after the name of a row.
// A dash and a number may belong to another name: "row Gate-2".
func (p *parser) problemAfterRow(c cursor) Problem {
	switch {
	case p.isRange(c) && p.atPoint(afterDash(c)):
		return Range
	case p.isSlash(c):
		return Slash
	default:
		return None
	}
}

// items reads the items of a section: "item 1", "items 1, 2 and 3".
func (p *parser) items(c cursor, number string) bool {
	next, many, ok := itemWord(c)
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

	problem := p.problemAfter(end)

	if inner, period := end.literal("."); period {
		if _, nested := inner.digits(); nested {
			problem = NestedItem
		}
	}

	if problem != None {
		p.fail(problem, &place)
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
	} else if problem := p.problemAfterRow(p.at); problem != None {
		p.fail(problem, &place)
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

	return c, !c.attached()
}

// section reads a section and returns its number without the sign.
func (p *parser) section(c cursor) (string, cursor, bool) {
	if start, ok := c.sign(); ok {
		n := p.forms.SectionLength(start.rest())
		end := start.move(n)

		return string(c.src[start.pos:end.pos]), end, n > 0
	}

	word, ok := c.literal("Appendix")
	if !ok {
		return "", c, false
	}

	letter, ok := word.spaces()
	if !ok || len(letter.rest()) == 0 ||
		letter.rest()[0] < 'A' || letter.rest()[0] > 'Z' ||
		isSmall(letter.move(1)) {
		return "", c, false
	}

	end := letter.move(1)

	if part, ok := end.literal("."); ok {
		if n := p.forms.SectionLength(part.rest()); n > 0 {
			end = part.move(n)
		}
	}

	return "Appendix " + string(c.src[letter.pos:end.pos]), end, true
}

// isSmall tells whether a small letter stands at the cursor: after the letter of
// an appendix it makes a word, as in "Appendix Above".
func isSmall(c cursor) bool {
	return len(c.rest()) > 0 && c.rest()[0] >= 'a' && c.rest()[0] <= 'z'
}

// itemWord reads the word "item" or "items" and the spaces after it.
func itemWord(c cursor) (next cursor, many, ok bool) {
	next, many = c.literal("items")
	if !many {
		if next, ok = c.literal("item"); !ok {
			return c, false, false
		}
	}

	next, ok = next.spaces()

	return next, many, ok
}

// atInner tells whether an item with a number or a row stands at the cursor.
func atInner(c cursor) bool {
	if number, _, ok := itemWord(c); ok {
		_, ok = number.digits()

		return ok
	}

	word, ok := c.literal("row")
	if ok {
		_, ok = word.spaces()
	}

	return ok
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

// isRange tells whether a dash and a point or a number follow a point. A number
// alone has no spaces around the dash: in "§3 - 4 attempts" the text after the
// dash is an explanation.
func (p *parser) isRange(c cursor) bool {
	next := afterDash(c)
	if next.pos == c.pos || c.bare || p.atID(next) {
		return false
	}

	if p.atPoint(next) {
		return true
	}

	spaced := bytes.ContainsAny(c.src[c.pos:next.pos], " \t")

	return !spaced && p.atNumber(next)
}

// afterDash returns the cursor after a dash and the spaces around it, or the same
// cursor if there is no dash.
func afterDash(c cursor) cursor {
	for _, dash := range []string{"-", "–"} {
		if next, ok := c.blanks().literal(dash); ok {
			return next.blanks()
		}
	}

	return c
}

// isSlash tells whether a slash and a point or a number follow a point.
func (p *parser) isSlash(c cursor) bool {
	next, ok := c.blanks().literal("/")
	next = next.blanks()

	return ok && !c.bare && !p.atID(next) && (p.atPoint(next) || p.atNumber(next))
}

// atID tells whether the identifier of a document stands at the cursor. With own
// forms it can look like a point or a number, but starts another reference.
func (p *parser) atID(c cursor) bool {
	start, end, ok := p.forms.NextID(c.src, c.pos)

	return ok && start == c.pos && standsAlone(c.src, start, end)
}

// atPoint tells whether a mark of a point stands at the cursor (SRD-002, §3.3).
func (p *parser) atPoint(c cursor) bool {
	_, signed := c.sign()
	_, _, section := p.section(c)

	return signed || section || atInner(c)
}

// atNumber tells whether the number of an item or of a section without its sign
// stands at the cursor.
func (p *parser) atNumber(c cursor) bool {
	_, ok := c.digits()

	return ok || p.forms.SectionLength(c.rest()) > 0
}
