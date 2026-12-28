package design

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// The default forms (SRD-002, §3.1).
const (
	DefaultID      = `(?:SAD|ADR)-[0-9]+(?:\.[0-9]+)*`
	DefaultSection = `[0-9]+[a-z]?(?:\.[0-9]+[a-z]?)*`
)

// appendix starts the notation of a section of an appendix.
const appendix = "Appendix "

// Forms are the forms of an identifier and of a section number that a project
// uses, in documents and in references alike (SAD-001, §3.1, item 8).
type Forms struct {
	// id is found anywhere in a text, title only at the start of the first
	// heading, with the colon after it.
	id, title *regexp.Regexp
	// section is found at the start of a text only.
	section *regexp.Regexp
	// version is an identifier with a version after it.
	version *regexp.Regexp
}

// NewForms compiles the regular expressions of an identifier and of a section
// number. It refuses an invalid one and one that fits an empty text.
func NewForms(id, section string) (*Forms, error) {
	for _, form := range []struct{ name, text string }{{"id", id}, {"section", section}} {
		// The form is compiled alone first: "a)(b" is valid only inside a group.
		if _, err := regexp.Compile(form.text); err != nil {
			return nil, fmt.Errorf("NewForms: invalid %s: %w", form.name, err)
		}

		// "\Q" without an end is valid only alone: it takes in what follows.
		whole, err := regexp.Compile(`^(?:` + form.text + `)$`)
		if err != nil {
			return nil, fmt.Errorf("NewForms: invalid %s: %w", form.name, err)
		}

		if whole.MatchString("") {
			return nil, fmt.Errorf("NewForms: invalid %s: %q fits an empty text", form.name, form.text)
		}
	}

	return &Forms{
		id:      regexp.MustCompile(`(?:` + id + `)`),
		title:   regexp.MustCompile(`^(?:` + id + `)`),
		section: regexp.MustCompile(`^(?:` + section + `)`),
		version: regexp.MustCompile(`((?:^|[^\pL\p{Nd}_-])(?:` + id + `))` +
			`(?:,?\s*\(` + number + `\)|,?\s*\(` + number + `|(?:,\s*|\s+)` + number + `)`),
	}, nil
}

// NextID returns the start and the end of the first text in the form of an
// identifier from the given position on, without conditions on the text around
// it. Nil forms and a position outside the text find nothing.
func (f *Forms) NextID(src []byte, from int) (start, end int, ok bool) {
	if f == nil || from < 0 {
		return 0, 0, false
	}

	for from < len(src) {
		at := f.id.FindIndex(src[from:])
		if at == nil {
			break
		}

		if at[1] > at[0] {
			return from + at[0], from + at[1], true
		}

		// The form fits an empty place here, which is no identifier.
		from += at[0] + 1
	}

	return 0, 0, false
}

// SectionLength returns the length of the section number at the start of the
// text, or 0 if there is none. Nil forms find nothing.
func (f *Forms) SectionLength(text []byte) int {
	if f == nil {
		return 0
	}

	return len(f.section.Find(text))
}

// titleID returns the identifier at the start of the first heading, or an empty
// string if there is none with a colon after it.
func (f *Forms) titleID(heading string) string {
	id := f.title.FindString(heading)
	if id == "" || len(heading) == len(id) || heading[len(id)] != ':' {
		return ""
	}

	return id
}

// headingNumber returns the notation of the section that the heading starts,
// without the sign "§", or an empty string if the heading has no number.
func (f *Forms) headingNumber(heading string) string {
	if n := f.SectionLength([]byte(heading)); n > 0 && endsNumber(heading[n:]) {
		return heading[:n]
	}

	if n := len(appendix) + 1; len(heading) >= n && heading[:len(appendix)] == appendix &&
		isLetter(heading[n-1]) && endsNumber(heading[n:]) {
		return heading[:n]
	}

	// The heading of a part gives the letter without the word "Appendix".
	if len(heading) > 2 && isLetter(heading[0]) && heading[1] == '.' {
		if n := f.SectionLength([]byte(heading[2:])); n > 0 && endsNumber(heading[2+n:]) {
			return appendix + heading[:2+n]
		}
	}

	return ""
}

// sectionNumber returns the notation of a section without the sign "§" if the
// whole text is one, such as "§1" or "Appendix A.2", or an empty string.
func (f *Forms) sectionNumber(text string) string {
	number, ok := strings.CutPrefix(text, "§")
	if !ok {
		letter, ok := strings.CutPrefix(text, appendix)
		if !ok || letter == "" || !isLetter(letter[0]) {
			return ""
		}

		if len(letter) == 1 {
			return text
		}

		if number, ok = strings.CutPrefix(letter[1:], "."); !ok {
			return ""
		}
	}

	if n := f.SectionLength([]byte(number)); n == 0 || n < len(number) {
		return ""
	}

	return strings.TrimPrefix(text, "§")
}

// isLetter tells whether the character can name an appendix.
func isLetter(c byte) bool {
	return c >= 'A' && c <= 'Z'
}

// endsNumber tells whether the text after a number lets it end there: an
// optional period, then a space or nothing.
func endsNumber(rest string) bool {
	if rest != "" && rest[0] == '.' {
		rest = rest[1:]
	}

	return rest == "" || rest[0] == ' '
}

// ErrNotDocument tells that a file is no design document.
var ErrNotDocument = errors.New("not a design document: " +
	"its first heading does not start with an identifier and a colon")
