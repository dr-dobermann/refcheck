package check

import (
	"fmt"
	"strings"
)

// Report is the result of a check.
type Report struct {
	// Problems are the wrong references in the order of the files and of their
	// text.
	Problems []Problem
	// Groups are the changes that affect a reference, in the order of the new
	// version. The one of the whole document is the last.
	Groups []Group
}

// Problem is a wrong reference.
type Problem struct {
	// Path is the path of the file.
	Path string
	// Message tells what is wrong (SRD-001, §5).
	Message string
	// Line is the line of the file, from 1.
	Line int
}

// Group is a changed or removed point, or the whole document, with the
// references that it affects.
type Group struct {
	// Point is the notation of the point, or the identifier of the document.
	Point string
	// Old and New are the texts of the point. A removed point has no new one,
	// and the document has neither.
	Old, New string
	// References are in the order of the files and of their text.
	References []Reference
	Removed    bool
}

// Reference is the place of an affected reference.
type Reference struct {
	Path string
	// Declaration is the declaration of a Go file, or empty.
	Declaration string
	Line        int
}

// String returns the report as it is printed (SRD-001, §5).
func (r Report) String() string {
	var b strings.Builder

	for _, p := range r.Problems {
		_, _ = fmt.Fprintf(&b, "%s:%d: %s\n", p.Path, p.Line, p.Message)
	}

	for _, g := range r.Groups {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}

		g.write(&b)
	}

	return b.String()
}

// write prints the group.
func (g Group) write(b *strings.Builder) {
	kind := "changed"
	if g.Removed {
		kind = "removed"
	}

	_, _ = fmt.Fprintf(b, "%s: %s\n", g.Point, kind)

	writeText(b, "-", g.Old)
	writeText(b, "+", g.New)

	for _, r := range g.References {
		_, _ = fmt.Fprintf(b, "  %s:%d", r.Path, r.Line)

		if r.Declaration != "" {
			b.WriteString("  " + r.Declaration)
		}

		b.WriteByte('\n')
	}
}

// writeText prints the lines of a text after the sign.
func writeText(b *strings.Builder, sign, text string) {
	if text == "" {
		return
	}

	for line := range strings.Lines(text) {
		b.WriteString(sign)

		if line = strings.TrimRight(line, "\r\n"); line != "" {
			b.WriteString(" " + line)
		}

		b.WriteByte('\n')
	}
}
