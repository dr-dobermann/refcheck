package criteria

import (
	"errors"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// textLimit is the number of characters of an unknown row name in a message.
const textLimit = 40

// The messages of SRD-001, §5, and SRD-002, §3.3.
var (
	ofForm = map[reference.Problem]string{
		reference.Version:      "a reference must not contain a version",
		reference.Range:        "a range is not allowed, name every point",
		reference.ItemList:     `write several items as "items 1 and 2"`,
		reference.MissingComma: "a comma is required right before the place",
		reference.Attached:     `a letter, a digit or "_" is attached to the number`,
		reference.NestedItem:   "a nested item cannot be named, refer to this one",
		reference.Slash:        `a slash is not allowed, name every point with a comma or "and"`,
		reference.NoNumber:     `a section number is required right after "§"`,
		reference.NoSection:    "a section is required right before an item or a row",
		reference.NoLetter:     `a letter is required right after "Appendix"`,
	}

	missing = map[design.Kind]string{
		design.KindSection: "no such section",
		design.KindItem:    "no such item",
		design.KindRow:     "no such row",
	}

	ambiguous = map[design.Kind]string{
		design.KindSection: "the place is ambiguous, refer to the document",
		design.KindItem:    "the place is ambiguous, refer to the section",
		design.KindRow:     "the place is ambiguous, refer to the section",
	}
)

// Problem tells what is wrong with a reference. It returns an empty string for a
// correct one and for one to another document.
func (c *Criteria) Problem(ref reference.Reference) (string, error) {
	if c == nil {
		return "", errors.New("Criteria.Problem: nil criteria")
	}

	if ref.ID != c.id() {
		return "", nil
	}

	if ref.Problem != reference.None {
		return notation(ref.ID, ref.Place) + ": " + ofForm[ref.Problem], nil
	}

	if c.after == nil {
		return ref.ID + ": no such document", nil
	}

	if ref.Place == nil {
		return "", nil
	}

	section := design.Place{Kind: design.KindSection, Section: ref.Place.Section}

	text, err := c.resolve(section)
	if err != nil || text != "" || ref.Place.Kind == design.KindSection {
		return text, err
	}

	if ref.Place.Kind == design.KindRow && ref.Place.Row == "" {
		return notation(ref.ID, &section) + ", row: no row of the section matches " +
			quote(ref.RowText), nil
	}

	return c.resolve(*ref.Place)
}

// resolve tells what is wrong with the place in the new version, or returns an
// empty string.
func (c *Criteria) resolve(place design.Place) (string, error) {
	match, err := c.after.Find(place)
	if err != nil || match == design.Unique {
		return "", err
	}

	texts := missing
	if match == design.Ambiguous {
		texts = ambiguous
	}

	return notation(c.id(), &place) + ": " + texts[place.Kind], nil
}

// notation returns the reference as it is written in code.
func notation(id string, place *design.Place) string {
	if place == nil {
		return id
	}

	return id + ", " + place.String()
}

// quote returns the beginning of the text after the word "row". The text is
// empty if the line ends after that word.
func quote(text string) string {
	if text == "" {
		return "the text on the next line"
	}

	if runes := []rune(text); len(runes) > textLimit {
		text = string(runes[:textLimit]) + "…"
	}

	return `"` + text + `"`
}
