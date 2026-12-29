package design

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// forms are the default forms.
var forms = func() *Forms {
	f, err := NewForms(DefaultID, DefaultSection)
	if err != nil {
		panic(err)
	}

	return f
}()

// parse parses the body of a document after its first heading.
func parse(t *testing.T, body string) *Document {
	t.Helper()

	doc, err := Parse([]byte("# ADR-01: Title\n\n"+body), forms)
	require.NoError(t, err)

	return doc
}

// find returns the result of a search with a valid place.
func find(t *testing.T, doc *Document, p Place) Match {
	t.Helper()

	m, err := doc.Find(p)
	require.NoError(t, err)

	return m
}

func sec(number string) Place {
	return Place{Kind: KindSection, Section: number}
}

func item(section string, number int) Place {
	return Place{Kind: KindItem, Section: section, Item: number}
}

func row(section, name string) Place {
	return Place{Kind: KindRow, Section: section, Row: name}
}

func TestParseIdentifier_SRD001_T4(t *testing.T) {
	tests := []struct {
		name, src, id string
	}{
		{"dotted number", "# ADR-07.02: Rules\n", "ADR-07.02"},
		{"plain number", "# SAD-001: Links\n", "SAD-001"},
		{"text before the heading", "intro\n\n# ADR-1: A\n", "ADR-1"},
		{"no colon", "# ADR-07.02 Rules\n", ""},
		{"other prefix", "# SRD-001: Check\n", ""},
		{"identifier in the second heading", "# Notes\n\n# ADR-1: A\n", ""},
		{"no heading", "ADR-1: A\n", ""},
		{"empty file", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Parse([]byte(tt.src), forms)
			assert.Equal(t, tt.id, doc.ID())

			if tt.id == "" {
				assert.ErrorIs(t, err, ErrNotDocument)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSections_SRD001_T4(t *testing.T) {
	doc := parse(t, "## 1. A\n\n### 1.2 B\n\n## 3\n\n"+
		"## Appendix A. Fields\n\n### A.2. Manifest\n\n## Notes\n\n## 4x\n\n"+
		"```\n## 5. In code\n```\n\n> ## 6. In a quote\n")

	for _, s := range []string{"1", "1.2", "3", "Appendix A", "Appendix A.2"} {
		assert.Equal(t, Unique, find(t, doc, sec(s)), s)
	}

	for _, s := range []string{"2", "A.2", "Notes", "4", "5", "6"} {
		assert.Equal(t, Missing, find(t, doc, sec(s)), s)
	}
}

// The examples of the section "Requirements for documents" of the README.
func TestReadmeExamples_SRD001_T4(t *testing.T) {
	forms, err := NewForms(DefaultID, DefaultSection)
	require.NoError(t, err)

	for _, title := range []string{"# ADR-07.02 Rules", "# ADR-07.02 - Rules", "# Design ADR-07.02: Rules", "---\na: b\n---\n\n# ADR-07.02: Rules"} {
		_, err = Parse([]byte(title+"\n"), forms)
		require.ErrorIs(t, err, ErrNotDocument, title)
	}

	for heading, want := range map[string]string{
		"## 3. Rules": "3", "### 3.1. Registry": "3.1", "### 3.1a. Marks": "3.1a", "## Appendix A. Fields": "Appendix A", "### A.1. Types": "Appendix A.1", "## 3 steps": "3",
		"## 3) Rules": "", "## §3 Rules": "", "## 3: Rules": "", "## Section 3": "", "**3. Rules**": "", "## Appendix 1. Fields": "",
	} {
		doc, err := Parse([]byte("# ADR-07.02: Rules\n\n"+heading+"\n"), forms)
		require.NoError(t, err)

		if want == "" {
			assert.Empty(t, doc.sections, heading)

			continue
		}

		assert.Equal(t, Unique, find(t, doc, sec(want)), heading)
	}

	const table = "| K | V |\n|---|---|\n| a | b |\n|  | c |\n"

	doc := parse(t, "## 1. A\n\n1. x\n1. y\n\n"+table+"\n## 2. B\n\n* x\n\n  "+strings.ReplaceAll(table, "\n|", "\n  |")+"\n> "+strings.ReplaceAll(table, "\n|", "\n> |"))
	assert.Equal(t, map[int]int{1: 1, 2: 1}, doc.sections["1"].items)
	assert.Equal(t, []string{"a"}, doc.sections["1"].rowNames)
	assert.Empty(t, doc.sections["2"].rowNames)
}

func TestSectionEnd_SRD001_T4(t *testing.T) {
	doc := parse(t, "1. before every section\n\n"+
		"## 1. A\n\n### Details\n\n1. of section 1\n\n"+
		"## Notes\n\n2. of no section\n\n"+
		"## 2. B\n\n### 2.1. C\n\n1. inner\n\n### Rest\n\n2. outer\n\n"+
		"### 2.2. D\n\n## End\n\n5. of no section\n")

	assert.Equal(t, Unique, find(t, doc, item("1", 1)))
	assert.Equal(t, Missing, find(t, doc, item("1", 2)))
	assert.Equal(t, Unique, find(t, doc, item("2.1", 1)))
	assert.Equal(t, Missing, find(t, doc, item("2.1", 2)))
	assert.Equal(t, Missing, find(t, doc, item("2", 1)))
	assert.Equal(t, Unique, find(t, doc, item("2", 2)))
	assert.Equal(t, Missing, find(t, doc, item("2.2", 5)))
	assert.Equal(t, Missing, find(t, doc, item("2", 5)))
}

func TestItems_SRD001_T4(t *testing.T) {
	doc := parse(t, "## 1. A\n\n3. three\n3. four\n\n   7. nested\n\n"+
		"## 2. B\n\n0. zero\n\n"+
		"## 3. C\n\n- bullet\n  1. nested\n\n> 2. quoted\n")

	assert.Equal(t, Unique, find(t, doc, item("1", 3)))
	assert.Equal(t, Unique, find(t, doc, item("1", 4)))
	assert.Equal(t, Missing, find(t, doc, item("1", 7)))
	assert.Equal(t, Unique, find(t, doc, item("2", 0)))
	assert.Equal(t, Missing, find(t, doc, item("3", 0)))
	assert.Equal(t, Missing, find(t, doc, item("3", 1)))
	assert.Equal(t, Missing, find(t, doc, item("3", 2)))
}

func TestRows_SRD001_T4(t *testing.T) {
	doc := parse(t, "| a | b |\n|---|---|\n| before | 1 |\n\n"+
		"## 1. A\n\n| Head | b |\n|---|---|\n| one | 1 |\n| | 2 |\n| two | 3 |\n\n"+
		"1. item\n\n   | x | y |\n   |---|---|\n   | nested | 1 |\n")

	names, err := doc.RowNames("1")
	require.NoError(t, err)
	assert.Equal(t, []string{"one", "two"}, names)

	assert.Equal(t, Unique, find(t, doc, row("1", "one")))

	for _, name := range []string{"Head", "nested", "before"} {
		assert.Equal(t, Missing, find(t, doc, row("1", name)), name)
	}

	names, err = doc.RowNames("9")
	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestRowName_SRD001_T4(t *testing.T) {
	tests := []struct {
		name, cell, want string
	}{
		{"code span", "`REQ-01..11`", "REQ-01..11"},
		{"emphasis and link", "**Gate** [G0](u.md)", "Gate G0"},
		{"HTML tag", "a<br>b", "ab"},
		{"autolink", "<http://a.kz>", "http://a.kz"},
		{"escaped pipe", `a \| b`, "a | b"},
		{"escaped pipe in code", "`a\\|b`", "a|b"},
		{"character references", "x &amp; &#35;", "x & #"},
		{"nested character reference", "&#38;amp;", "&amp;"},
		{"leading zero in a reference", "&#065;", "A"},
		{"code without a character", "&#0; &#xD800; &#9999999;", "\ufffd \ufffd \ufffd"},
		{"unknown entity", "&nosuch;", "&nosuch;"},
		{"spaces at the ends", "&#32;one&#9;", "one"},
		{"hexadecimal reference", "&#x26;", "&"},
		{"no-break space", "a&nbsp;b", "a\u00a0b"},
		{"escaped character reference", `\&amp;`, "&amp;"},
		{"backslash before a letter", `a\b`, `a\b`},
		{"entity in code", "`&amp;`", "&amp;"},
		{"spaces", "a  \t b", "a b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := parse(t, "## 1. A\n\n| h | v |\n|---|---|\n| "+
				tt.cell+" | 1 |\n")

			names, err := doc.RowNames("1")
			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, names)
		})
	}
}

// A heading of several lines is one text.
func TestHeadingOfSeveralLines_SRD001_T4(t *testing.T) {
	doc := parse(t, "Appendix\nB. Long\n---\n\nAppendix\r\nC. Long\r\n---\r\n\n"+
		"`Appendix\nD. Code`\n---\n\n`Appendix\r\nE. Code`\r\n---\r\n")

	assert.Equal(t, Unique, find(t, doc, sec("Appendix B")))
	assert.Equal(t, Unique, find(t, doc, sec("Appendix C")))
	assert.Equal(t, Unique, find(t, doc, sec("Appendix D")))
	assert.Equal(t, Unique, find(t, doc, sec("Appendix E")))
}

func TestAmbiguous_SRD001_T4(t *testing.T) {
	table := "| h | v |\n|---|---|\n| same | 1 |\n\n"
	doc := parse(t, "## 1. A\n\n1. a\n2. b\n\ntext\n\n1. c\n\n"+
		table+"text\n\n"+table+
		"| h | v |\n|---|---|\n| twice | 1 |\n| twice | 2 |\n\n"+
		"## 2. B\n\n1. a\n\n"+table+"## 2. C\n")

	assert.Equal(t, Unique, find(t, doc, sec("1")))
	assert.Equal(t, Ambiguous, find(t, doc, item("1", 1)))
	assert.Equal(t, Unique, find(t, doc, item("1", 2)))
	assert.Equal(t, Ambiguous, find(t, doc, row("1", "same")))
	assert.Equal(t, Ambiguous, find(t, doc, row("1", "twice")))

	names, err := doc.RowNames("1")
	require.NoError(t, err)
	assert.Equal(t, []string{"same", "twice"}, names)

	for _, p := range []Place{sec("2"), item("2", 1), item("2", 9), row("2", "same")} {
		assert.Equal(t, Ambiguous, find(t, doc, p), p.String())
	}

	names, err = doc.RowNames("2")
	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestPlaceString_SRD001_T4(t *testing.T) {
	tests := map[string]Place{
		"§3.1":                    sec("3.1"),
		"Appendix A.2":            sec("Appendix A.2"),
		"§3.1, item 0":            item("3.1", 0),
		"Appendix A, item 4":      item("Appendix A", 4),
		"§4, row STRUCT-KIND (a)": row("4", "STRUCT-KIND (a)"),
	}

	for want, p := range tests {
		assert.Equal(t, want, p.String())
	}
}

// The names returned to a caller do not share memory with the document.
func TestRowNamesCopy_SRD001_T4(t *testing.T) {
	doc := parse(t, "## 1. A\n\n| h | v |\n|---|---|\n| one | 1 |\n")

	names, err := doc.RowNames("1")
	require.NoError(t, err)

	names[0] = "changed"

	names, err = doc.RowNames("1")
	require.NoError(t, err)
	assert.Equal(t, []string{"one"}, names)
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	doc := parse(t, "## 1. A\n")

	var none *Document

	tests := []struct {
		name  string
		doc   *Document
		place Place
		want  string
	}{
		{"nil document", none, sec("1"), "Document.Find: nil document"},
		{"no kind", doc, Place{Section: "1"}, "Document.Find: invalid place: unknown kind 0"},
		{"unknown kind", doc, Place{Kind: 9, Section: "1"},
			"Document.Find: invalid place: unknown kind 9"},
		{"empty section", doc, sec(""), "Document.Find: invalid place: empty section"},
		{"negative item", doc, item("1", -1), "Document.Find: invalid place: negative item -1"},
		{"empty row", doc, row("1", ""), "Document.Find: invalid place: empty row name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.doc.Find(tt.place)
			assert.EqualError(t, err, tt.want)
		})
	}

	_, err := none.RowNames("1")
	require.EqualError(t, err, "Document.RowNames: nil document")

	_, err = doc.RowNames("")
	assert.EqualError(t, err, "Document.RowNames: empty section")
}

func TestIDOfNilDocument_SRD001_T9(t *testing.T) {
	var doc *Document

	assert.Empty(t, doc.ID())
}

func TestTitleLine_SRD003_T5(t *testing.T) {
	for text, want := range map[string]int{
		"# ADR-1: A":                   1,
		"\n\n# ADR-1: A\n\n# ADR-1: B": 3,
		"a\n\nb\r\n\r\n#   ADR-1: A":   5,
		"a\n\nADR-1: A\nB\n===":        3,
		"a\n\n# [**`ADR-1`**](a): A":   3,
		"# _ADR-1_: A":                 0,
		"# ADR\\-1: A":                 0,
		"# <a name=\"b\"></a>ADR-1: A": 0,
	} {
		doc, err := Parse([]byte(text), forms)
		require.NoError(t, err)
		assert.Equal(t, want, doc.TitleLine(), text)
	}

	// A form of a project can start with a mark itself.
	marked, err := NewForms(`\*[0-9]+`, DefaultSection)
	require.NoError(t, err)

	doc, err := Parse([]byte("a\n\n# *1: V2"), marked)
	require.NoError(t, err)
	assert.Equal(t, 3, doc.TitleLine())

	doc = nil
	assert.Zero(t, doc.TitleLine())
}
