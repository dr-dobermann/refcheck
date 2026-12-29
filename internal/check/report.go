package check

import (
	"fmt"
	"strings"
	"sync"

	"github.com/dr-dobermann/refcheck/internal/criteria"
	"github.com/dr-dobermann/refcheck/internal/godecl"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// report is the result for one file.
type report struct {
	path string
	// problems are the wrong references in the order of the text.
	problems []problem
	// groups are the changes that affect a reference of the file.
	groups []group
	// own tells that the file is the new version of the document itself.
	own bool
}

// problem is a wrong reference.
type problem struct {
	message string
	line    int
}

// group is a change with the places that it affects, in the order of the text.
type group struct {
	places []place
	change criteria.Change
}

// place is a line of the file. The declaration is empty if there is none.
type place struct {
	declaration string
	line        int
}

// addProblems adds the wrong references.
func (r *report) addProblems(rules *criteria.Criteria, refs []reference.Reference) error {
	for _, ref := range refs {
		message, err := rules.Problem(ref)
		if err != nil {
			return err
		}

		if message != "" {
			r.problems = append(r.problems, problem{line: ref.Line, message: message})
		}
	}

	return nil
}

// addAffected adds the changes that affect the references.
func (r *report) addAffected(rules *criteria.Criteria, refs []reference.Reference, name nameFunc) error {
	for _, change := range rules.Changes() {
		places, err := affected(change, refs, r.own, name)
		if err != nil {
			return err
		}

		if len(places) > 0 {
			r.groups = append(r.groups, group{change: change, places: places})
		}
	}

	return nil
}

// affected returns the places that the change affects, every line once.
func affected(change criteria.Change, refs []reference.Reference, own bool, name nameFunc) ([]place, error) {
	var places []place

	last := 0

	for _, ref := range refs {
		if ref.Line == last || !change.Affects(ref, own) {
			continue
		}

		last = ref.Line

		declaration, err := name(ref.Line)
		if err != nil {
			return nil, err
		}

		places = append(places, place{line: ref.Line, declaration: declaration})
	}

	return places, nil
}

// nameFunc returns the name of the declaration at a line, or an empty string.
type nameFunc func(line int) (string, error)

// declarationNames returns the function for a file. Go files are parsed at its
// first call, other files have no names.
func declarationNames(path string, content []byte) nameFunc {
	if !strings.HasSuffix(path, ".go") {
		return func(int) (string, error) { return "", nil }
	}

	parse := sync.OnceValue(func() *godecl.File { return godecl.Parse(content) })

	return func(line int) (string, error) { return parse().Name(line) }
}

// empty tells that the file has no findings.
func (r report) empty() bool {
	return len(r.problems) == 0 && len(r.groups) == 0
}

// result returns the numbers of files for this one.
func (r report) result() Result {
	result := Result{Processed: 1}

	if !r.empty() {
		result.Findings = 1
	}

	if len(r.problems) > 0 {
		result.Wrong = 1
	}

	return result
}

// String returns the report as it is printed (SRD-001, §5).
func (r report) String() string {
	if r.empty() {
		return r.path + ": nothing to report\n"
	}

	var b strings.Builder

	for _, p := range r.problems {
		_, _ = fmt.Fprintf(&b, "%s:%d: %s\n", r.path, p.line, p.message)
	}

	for _, g := range r.groups {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}

		r.writeGroup(&b, g)
	}

	b.WriteByte('\n')

	return b.String()
}

// writeGroup writes a change with its places.
func (r report) writeGroup(b *strings.Builder, g group) {
	kind := "changed"
	if g.change.Removed {
		kind = "removed"
	}

	_, _ = fmt.Fprintf(b, "%s: %s\n", g.change.Point, kind)

	writeText(b, "-", g.change.Old)
	writeText(b, "+", g.change.New)

	for _, p := range g.places {
		_, _ = fmt.Fprintf(b, "  %s:%d", r.path, p.line)

		if p.declaration != "" {
			b.WriteString("  " + p.declaration)
		}

		b.WriteByte('\n')
	}
}

// writeText writes the lines of a text after the sign.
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
