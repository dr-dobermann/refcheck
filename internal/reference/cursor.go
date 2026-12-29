package reference

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

// markers are the comment markers that a continuation line may start with. A
// marker stands before every other marker that is its prefix.
var markers = [][]byte{
	[]byte("///"), []byte("//!"), []byte("//"),
	[]byte("/**"), []byte("/*"), []byte("*"),
	[]byte("<!--"), []byte("--"),
	[]byte("#"), []byte(";"), []byte("%"),
}

// signs are the forms of the section sign: the character and its JSON escapes.
var signs = []string{"§", `\u00a7`, `\u00A7`}

// cursor is a position in the text of a file. It is a value: a failed attempt
// to read something leaves the caller's cursor where it was.
type cursor struct {
	src []byte
	pos int
	// bare tells that the reference has crossed a line break after which no
	// comment marker stands, so the text may be code.
	bare bool
	// italic tells that a "_" of the reference has opened italics.
	italic bool
	// textAt is the end of the run of mark characters around the cursor, if the
	// cursor stands before it.
	textAt int
}

// rest returns the text from the cursor on.
func (c cursor) rest() []byte {
	return c.src[c.pos:]
}

// move returns the cursor n bytes further.
func (c cursor) move(n int) cursor {
	c.pos += n

	return c
}

// literal reads exactly the given text.
func (c cursor) literal(s string) (cursor, bool) {
	if !bytes.HasPrefix(c.rest(), []byte(s)) {
		return c, false
	}

	return c.move(len(s)), true
}

// sign reads the section sign.
func (c cursor) sign() (cursor, bool) {
	for _, s := range signs {
		if next, ok := c.literal(s); ok {
			return next, true
		}
	}

	return c, false
}

// digits reads one or more digits.
func (c cursor) digits() (cursor, bool) {
	n := 0
	for n < len(c.rest()) && c.rest()[n] >= '0' && c.rest()[n] <= '9' {
		n++
	}

	return c.move(n), n > 0
}

// blanks skips spaces and tabs of the current line.
func (c cursor) blanks() cursor {
	return c.move(len(c.rest()) - len(bytes.TrimLeft(c.rest(), " \t")))
}

// spaces skips what plainSpaces does and the marks on both sides. It returns
// false if there was no space.
func (c cursor) spaces() (cursor, bool) {
	next, spaced := c.loose()

	if after, ok := next.textBreak(); ok {
		next, _ = after.loose()
		spaced = true
	}

	return next, spaced
}

// plainSpaces skips spaces and at most one line break with the comment marker of
// the next line (SRD-001, FR-5). It returns false if there was nothing to
// skip. A break before an empty line is not skipped: the reference ends there.
func (c cursor) plainSpaces() (cursor, bool) {
	inLine := c.blanks()

	next, ok := inLine.lineBreak()
	if !ok {
		return inLine, inLine.pos > c.pos
	}

	return next, true
}

// lineBreak skips a line break with the indentation and the comment marker of
// the next line, unless nothing else stands on that line or it starts with the
// end of a comment.
func (c cursor) lineBreak() (cursor, bool) {
	next, ok := c.nextLine()
	if !ok {
		return c, false
	}

	bare := true

	stars := next.move(len(next.rest()) - len(bytes.TrimLeft(next.rest(), "*")))
	if stars.pos > next.pos && bytes.HasPrefix(stars.rest(), []byte("/")) {
		return c, false
	}

	for _, m := range markers {
		if bytes.HasPrefix(next.rest(), m) {
			next = next.move(len(m)).blanks()
			bare = false

			break
		}
	}

	if len(next.rest()) == 0 || next.rest()[0] == '\n' || next.rest()[0] == '\r' {
		return c, false
	}

	next.bare = c.bare || bare

	return next, true
}

// nextLine skips a line break with the indentation of the next line.
func (c cursor) nextLine() (cursor, bool) {
	next, ok := c.literal("\r\n")
	if !ok {
		if next, ok = c.literal("\n"); !ok {
			return c, false
		}
	}

	return next.blanks(), true
}

// line returns the text up to the end of the current line without the spaces
// around it. A no-break space is not a space here (SRD-001, §3.3).
func (c cursor) line() []byte {
	line, _, _ := bytes.Cut(c.rest(), []byte("\n"))

	return bytes.Trim(line, " \t\r")
}

// atWord tells whether a letter or a digit stands at the cursor.
func (c cursor) atWord() bool {
	r, _ := utf8.DecodeRune(c.rest())

	return isWord(r)
}

// attached tells whether the text at the cursor belongs to the number or the name
// before it: a letter, a digit or "_".
func (c cursor) attached() bool {
	return c.atWord() || bytes.HasPrefix(c.rest(), []byte("_"))
}

// isWord tells whether the character is a letter or a digit.
func isWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
