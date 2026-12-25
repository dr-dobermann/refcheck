package design

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

// reference is a character reference: "&amp;", "&#38;" or "&#x26;". The groups
// are the digits of a decimal and of a hexadecimal one.
var reference = regexp.MustCompile(
	`&(?:#(\d{1,7})|#[xX]([0-9a-fA-F]{1,6})|[a-zA-Z][a-zA-Z0-9]*);`)

// lineBreaks are the line breaks that the parser leaves in a code span.
var lineBreaks = regexp.MustCompile(`\r?\n`)

// rendered returns the text of a block as a reader sees it: without markup and
// HTML tags, with one space for every run of spaces. A no-break space is not a
// space here (SRD-001, §3.3).
func rendered(block ast.Node, src []byte) string {
	var b strings.Builder

	writeText(&b, block, src)

	return strings.Join(strings.FieldsFunc(b.String(), isSpace), " ")
}

// isSpace tells a space of a document from other characters.
func isSpace(r rune) bool {
	return r == ' ' || r == '\t'
}

// writeText writes the text of the children of the node.
func writeText(b *strings.Builder, node ast.Node, src []byte) {
	for c := node.FirstChild(); c != nil; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Text:
			value := n.Segment.Value(src)
			if node.Kind() == ast.KindCodeSpan {
				value = lineBreaks.ReplaceAll(value, []byte(" "))
			} else {
				value = unescape(value)
			}

			b.Write(value)

			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.AutoLink:
			b.Write(n.Label(src))
		default:
			writeText(b, c, src)
		}
	}
}

// unescape resolves backslash escapes and character references, which the
// parser leaves in the text. An escaped "&" does not start a reference.
func unescape(value []byte) []byte {
	var out []byte

	for {
		i := bytes.IndexByte(value, '\\')
		if i < 0 {
			return append(out, resolve(value)...)
		}

		out = append(out, resolve(value[:i])...)
		value = value[i+1:]

		if len(value) == 0 || !util.IsPunct(value[0]) {
			out = append(out, '\\')

			continue
		}

		out = append(out, value[0])
		value = value[1:]
	}
}

// resolve replaces every character reference once: the result of one reference
// is never read as a part of another.
func resolve(value []byte) []byte {
	return reference.ReplaceAllFunc(value, func(ref []byte) []byte {
		groups := reference.FindSubmatch(ref)

		switch {
		case len(groups[1]) > 0:
			return character(string(groups[1]), 10)
		case len(groups[2]) > 0:
			return character(string(groups[2]), 16)
		default:
			return util.ResolveEntityNames(ref)
		}
	})
}

// character returns the character with the given code, or U+FFFD if there is no
// such character. The parser's own function reads "065" as an octal number.
func character(digits string, base int) []byte {
	code, err := strconv.ParseInt(digits, base, 32)
	if err != nil || code == 0 {
		code = utf8.RuneError
	}

	return utf8.AppendRune(nil, rune(code))
}
