package design

import (
	"errors"
	"fmt"
	"strings"
)

// Kind is the kind of a point.
type Kind int

// Kinds of points (SAD-001, §3.1, item 2).
const (
	KindSection Kind = iota + 1
	KindItem
	KindRow
)

// Place names a point of a document. Kind tells which of the other fields are
// used: Item has no value that would mean "no item", because a numbered list
// may start with 0.
type Place struct {
	// Section is the notation of the section without the sign "§": "3.1",
	// "2.13b", "Appendix A.2".
	Section string
	// Row is the name of a table row.
	Row string
	// Kind is the kind of the point.
	Kind Kind
	// Item is the number of a list item.
	Item int
}

// String returns the notation of the place: "§3.1, item 4".
func (p Place) String() string {
	section := p.Section
	if section != "" && !strings.HasPrefix(section, appendix) {
		section = "§" + section
	}

	switch p.Kind {
	case KindItem, KindRow:
		return section + ", " + p.inSection()
	default:
		return section
	}
}

// inSection returns the notation of the place inside its section: "item 4".
func (p Place) inSection() string {
	switch p.Kind {
	case KindItem:
		return fmt.Sprintf("item %d", p.Item)
	case KindRow:
		return "row " + p.Row
	default:
		return p.String()
	}
}

// validate tells what is wrong with the place, or returns nil.
func (p Place) validate() error {
	switch {
	case p.Kind < KindSection || p.Kind > KindRow:
		return fmt.Errorf("unknown kind %d", p.Kind)
	case p.Section == "":
		return errors.New("empty section")
	case p.Kind == KindItem && p.Item < 0:
		return fmt.Errorf("negative item %d", p.Item)
	case p.Kind == KindRow && p.Row == "":
		return errors.New("empty row name")
	default:
		return nil
	}
}
