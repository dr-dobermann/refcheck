package reference

import (
	"math"
	"strconv"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// parser reads one reference by the grammar of SRD-001, §3.3, as SRD-002, §3.3
// and SRD-003, §3.1 and §3.2 change it.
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
	if p.version() {
		return
	}

	next, ok := p.at.token(",")
	if ok {
		next, _ = next.spaces()
		ok = p.place(next)
	}

	if !ok {
		if !p.missingComma(nil) {
			p.add(nil)
		}

		return
	}

	for more := true; more; {
		more = !p.done && p.nextPlace()
	}

	if !p.done {
		p.missingComma(p.last())
	}
}

// add adds a reference to the place, or to the document if the place is nil.
func (p *parser) add(place *design.Place) {
	p.found = append(p.found, Reference{ID: p.id, Line: p.line, Place: place})
}

// last returns the last point found, or nil if there is none.
func (p *parser) last() *design.Place {
	if len(p.found) == 0 {
		return nil
	}

	return p.found[len(p.found)-1].Place
}

// fail replaces everything found in the reference with the problem.
func (p *parser) fail(problem Problem, place *design.Place) {
	p.done = true
	p.found = []Reference{
		{ID: p.id, Line: p.line, Place: place, Problem: problem},
	}
}

// version reports a version after the identifier, whatever joins them (SRD-003,
// §3.3). After a break without a marker the text may be code.
func (p *parser) version() bool {
	next := p.at.gap()
	if next.bare || !next.atEdition() {
		return false
	}

	p.fail(Version, nil)

	return true
}

// missingComma reports a point that something else than a separator joins to the
// text before it (SRD-003, §3.2). The section sign is enough: without a number it
// is an unfinished place, not an explanation.
func (p *parser) missingComma(last *design.Place) bool {
	next := p.at.gap()
	if end, ok := p.point(next); !ok || end.bare || p.atID(next) {
		return false
	}

	p.fail(MissingComma, last)

	return true
}

// nextPlace reads a separator and the place after it.
func (p *parser) nextPlace() bool {
	for _, separator := range []string{",", ";"} {
		if next, ok := p.at.token(separator); ok {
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

	if next, comma := end.token(","); comma {
		next, _ = next.spaces()
		if p.items(next, number) || p.row(next, number) {
			return true
		}
	}

	p.add(&place)

	return true
}

// unfinished reports a sign without a number, an appendix without a letter, and an item or a row without a
// section. After a break without a marker the text may be code.
func (p *parser) unfinished(c cursor) bool {
	if c.bare {
		return false
	}

	problem := NoSection
	if _, ok := c.sign(); ok {
		problem = NoNumber
	} else if _, ok := numberedAppendix(c); ok {
		problem = NoLetter
	} else if _, ok := inner(c); !ok {
		return false
	}

	p.fail(problem, p.last())

	return true
}

// problemAfter returns the problem that stands right after a section or an item.
func (p *parser) problemAfter(c cursor) Problem {
	split, part := c.part()

	switch {
	case c.marks().attached(), split && part:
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
	next, _ := afterDash(c)

	switch {
	case p.isRange(c) && p.atPoint(next):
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
				p.fail(ItemList, p.last())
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

	if _, nested := end.part(); nested {
		problem = NestedItem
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

	// The marks right before the name are compared with it.
	start, ok := word.marks().plainSpaces()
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

// inner reads the mark of an item, with its number, or of a row.
func inner(c cursor) (cursor, bool) {
	if number, _, ok := itemWord(c); ok {
		return number.digits()
	}

	word, ok := c.literal("row")
	if !ok {
		return c, false
	}

	return word.spaces()
}

// nextItem reads the separator before one more number of an item. The number
// after "and" is the last one of the list.
func nextItem(c cursor) (next cursor, last, ok bool) {
	if next, ok = c.token(","); ok {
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
	next, _ := c.token(",")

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
	next, spaced := afterDash(c)
	if next.pos == c.pos || c.bare || p.atID(next) {
		return false
	}

	if p.atPoint(next) {
		return true
	}

	return !spaced && p.atNumber(next)
}

// afterDash returns the cursor after a dash and the spaces and marks around it, or
// the same cursor if there is no dash. It tells whether there was a space.
func afterDash(c cursor) (next cursor, spaced bool) {
	start, before := c.loose()

	for _, dash := range []string{"-", "–"} {
		if end, ok := start.literal(dash); ok {
			next, spaced = end.loose()

			return next, before || spaced
		}
	}

	return c, false
}

// isSlash tells whether a slash and a point or a number follow a point.
func (p *parser) isSlash(c cursor) bool {
	next, ok := c.slash()
	next, _ = next.loose()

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
	_, ok := p.point(c)

	return ok
}

// point reads a mark of a point.
func (p *parser) point(c cursor) (cursor, bool) {
	if end, ok := c.sign(); ok {
		return end, true
	}

	if _, end, ok := p.section(c); ok {
		return end, true
	}

	if end, ok := numberedAppendix(c); ok {
		return end, true
	}

	return inner(c)
}

// numberedAppendix reads "Appendix 1": an appendix has a letter. After a break
// without a marker the number may be code.
func numberedAppendix(c cursor) (cursor, bool) {
	word, ok := c.literal("Appendix")
	if !ok {
		return c, false
	}

	number, ok := word.spaces()
	if !ok || number.bare {
		return c, false
	}

	return number.digits()
}

// atNumber tells whether the number of an item or of a section without its sign
// stands at the cursor.
func (p *parser) atNumber(c cursor) bool {
	_, ok := c.digits()

	return ok || p.forms.SectionLength(c.rest()) > 0
}
