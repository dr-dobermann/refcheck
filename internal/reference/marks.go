package reference

import (
	"bytes"
	"unicode/utf8"
)

// punctuation has the characters that a backslash escapes in Markdown.
var punctuation = []byte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~")

// maxDepth is the most pairs that may stand inside each other in the address of a
// link. It limits the time for a line with many opening ones.
const maxDepth = 32

// joints are the characters of a gap besides the slash.
var joints = []string{",", ";", "(", ":", "-", "–", "—"}

// marks skips the marks of Markdown at the cursor (SRD-003, §3.1).
func (c cursor) marks() cursor {
	for {
		next, ok := c.mark()
		if !ok {
			return c
		}

		c = next
	}
}

// mark reads one mark. A link takes its address along.
func (c cursor) mark() (cursor, bool) {
	if len(c.rest()) == 0 || c.atCommentEnd() {
		return c, false
	}

	switch c.rest()[0] {
	case '`', '*', '[':
		return c.move(1), true
	case ']':
		return c.move(1).address(), true
	case '_':
		return c.underscore()
	default:
		return c, false
	}
}

// underscore reads a "_" that opens or closes italics. Any other one belongs to
// the text around it.
func (c cursor) underscore() (cursor, bool) {
	next := c.move(1)
	before, _ := utf8.DecodeLastRune(c.src[:c.pos])

	text := next.beforeText()
	next.textAt = text.pos
	_, signed := text.sign()

	if !isWord(before) && (signed || text.atWord()) {
		next.italic = true

		return next, true
	}

	return next, c.italic
}

// address skips the address of a link: a text in "(…)" or "[…]" that ends on the
// same line.
func (c cursor) address() cursor {
	for _, pair := range []string{"()", "[]"} {
		inner, ok := c.literal(pair[:1])
		if !ok {
			continue
		}

		if n := pairEnd(inner.rest(), pair); n >= 0 {
			return inner.move(n + 1)
		}
	}

	return c
}

// pairEnd returns the position of the character that closes a pair opened before
// the text, or of the first closing one if the pair is not closed on the line.
// It returns -1 if there is none.
func pairEnd(text []byte, pair string) int {
	first := -1

	for i, depth := 0, 1; i < len(text) && text[i] != '\n' && depth <= maxDepth; i++ {
		switch text[i] {
		case pair[0]:
			depth++
		case pair[1]:
			depth--
			if depth == 0 {
				return i
			}

			if first < 0 {
				first = i
			}
		}
	}

	return first
}

// atCommentEnd tells whether the "*/" of a comment stands at the cursor. After
// another "*" or before a section sign it is a mark and a slash.
func (c cursor) atCommentEnd() bool {
	after, ok := c.literal("*/")
	if !ok || bytes.HasSuffix(c.src[:c.pos], []byte("*")) {
		return false
	}

	_, signed := after.beforeText().sign()

	return !signed
}

// beforeText skips the characters of marks that can stand before a text, whether
// they are marks here or not.
func (c cursor) beforeText() cursor {
	if c.pos < c.textAt {
		return c.move(c.textAt - c.pos)
	}

	return c.move(len(c.rest()) - len(bytes.TrimLeft(c.rest(), "`*[_")))
}

// part tells whether a period and one more number follow a number, and whether
// marks split them.
func (c cursor) part() (split, ok bool) {
	period, ok := c.token(".")
	if !ok {
		return false, false
	}

	number := period.marks()
	_, ok = number.digits()

	return number.pos > c.pos+len("."), ok
}

// atEdition tells whether a version starts at the cursor: "v.2", "V2" or "v. 2".
func (c cursor) atEdition() bool {
	next, ok := c.literal("v")
	if !ok {
		if next, ok = c.literal("V"); !ok {
			return false
		}
	}

	next, _ = next.token(".")
	next, _ = next.loose()
	_, ok = next.digits()

	return ok
}

// token reads exactly the given text after any marks.
func (c cursor) token(s string) (cursor, bool) {
	next, ok := c.marks().literal(s)
	if !ok {
		return c, false
	}

	return next, true
}

// slash reads a slash after any marks and spaces of the line. Two of them start a
// comment.
func (c cursor) slash() (cursor, bool) {
	next, _ := c.loose()

	next, ok := next.literal("/")
	if !ok || bytes.HasPrefix(next.rest(), []byte("/")) {
		return c, false
	}

	return next, true
}

// gap skips everything that may join two points by mistake: spaces with at most
// one line break, marks, separators, parentheses, dashes, colons and slashes
// (SRD-003, §3.2). It ends before a line that starts with "*".
func (c cursor) gap() cursor {
	broken := false

	for {
		next, _ := c.loose()

		if after, ok := next.textBreak(); ok && !broken && !next.beforeStar() {
			next, broken = after, true
		}

		next = next.joint()
		if next.pos == c.pos {
			return c
		}

		c = next
	}
}

// beforeStar tells whether the next line starts with "*". That may be a list item
// of Markdown or the next line of a comment: only a separator goes over it.
func (c cursor) beforeStar() bool {
	next, ok := c.nextLine()

	return ok && bytes.HasPrefix(next.rest(), []byte("*"))
}

// textBreak skips a line break as lineBreak does, unless a list item starts on
// the next line: it is another text.
func (c cursor) textBreak() (cursor, bool) {
	next, ok := c.lineBreak()
	if !ok {
		return c, false
	}

	for _, bullet := range []string{"*", "-", "–", "—"} {
		if after, ok := next.literal(bullet); ok && after.blanks().pos > after.pos {
			return c, false
		}
	}

	return next, true
}

// joint skips one separator or character of a gap, if there is one.
func (c cursor) joint() cursor {
	if next, ok := c.slash(); ok {
		return next
	}

	if next, ok := c.literal("and"); ok && !next.marks().attached() {
		return next
	}

	for _, s := range joints {
		if next, ok := c.literal(s); ok {
			return next
		}
	}

	return c
}

// loose skips the marks, spaces and tabs of the current line and tells whether
// there was a space.
func (c cursor) loose() (next cursor, spaced bool) {
	for next = c.marks(); ; {
		after := next.blanks()
		if after.pos == next.pos {
			return next, spaced
		}

		next, spaced = after.marks(), true
	}
}

// rowName reads the name of a row and ignores the marks around and inside it
// (SRD-003, §3.1, item 5).
func rowName(c cursor, name string) (cursor, bool) {
	for i, r := range name {
		var ok bool
		if c, ok = c.nameRune(r, i == 0); !ok {
			return c, false
		}
	}

	return c, !c.closing().attached()
}

// nameRune reads one character of the name of a row after the marks before it.
func (c cursor) nameRune(r rune, first bool) (cursor, bool) {
	for {
		if next, ok := c.exactly(r); ok {
			return next, true
		}

		next, ok := c.nameMark(first)
		if !ok {
			return c, false
		}

		c = next
	}
}

// exactly reads one character of the name of a row. A space matches any spaces,
// a line break included.
func (c cursor) exactly(r rune) (cursor, bool) {
	switch r {
	case ' ':
		return c.plainSpaces()
	case '§':
		return c.sign()
	default:
		return c.literal(string(r))
	}
}

// nameMark reads a mark before a character of the name of a row: before the first
// one more of them count.
func (c cursor) nameMark(first bool) (cursor, bool) {
	if len(c.rest()) == 0 || c.atCommentEnd() {
		return c, false
	}

	switch mark := c.rest()[0]; {
	case mark == '`' || mark == '*' || first && mark == '[':
		return c.move(1), true
	case first && mark == '_':
		c.italic = true

		return c.move(1), true
	case mark == '\\':
		return c.move(1), c.move(1).atPunctuation()
	default:
		return c, false
	}
}

// closing skips the marks after the name of a row.
func (c cursor) closing() cursor {
	for len(c.rest()) > 0 {
		switch mark := c.rest()[0]; {
		case mark == '`' || mark == '*' || mark == '_' && c.italic:
			c = c.move(1)
		case mark == ']':
			c = c.move(1).address()
		default:
			return c
		}
	}

	return c
}

// atPunctuation tells whether a character that Markdown can escape stands at the
// cursor.
func (c cursor) atPunctuation() bool {
	return len(c.rest()) > 0 && bytes.IndexByte(punctuation, c.rest()[0]) >= 0
}
