package reference

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// forms are the default forms.
var forms = func() *design.Forms {
	f, err := design.NewForms(design.DefaultID, design.DefaultSection)
	if err != nil {
		panic(err)
	}

	return f
}()

// rowsOf is the only table of the tests: §4 of ADR-1.
func rowsOf(id, section string) []string {
	if id == "ADR-1" && section == "4" {
		return []string{"Gate", "Gate G0", "a, b", "STRUCT-KIND", "§2 text"}
	}

	return nil
}

var problems = map[Problem]string{
	Version: "version", Range: "range", ItemList: "item list",
	MissingComma: "missing comma", Attached: "attached", NestedItem: "nested item",
	Slash: "slash", NoNumber: "no number", NoSection: "no section", NoLetter: "no letter",
}

// find returns the references in a short form: "ADR-1, §3, item 4", with the
// problem or the text of an unknown row in brackets.
func find(t *testing.T, src string) []string {
	t.Helper()

	refs, err := Find([]byte(src), forms, rowsOf)
	require.NoError(t, err)

	found := []string{}

	for _, r := range refs {
		s := r.ID
		if r.Place != nil {
			s += ", " + r.Place.String()
		}

		if r.Problem != None {
			s += " [" + problems[r.Problem] + "]"
		}

		if r.RowText != "" {
			s += "[" + r.RowText + "]"
		}

		found = append(found, s)
	}

	return found
}

type findCase struct {
	name, src string
	want      []string
}

func check(t *testing.T, tests []findCase) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, find(t, tt.src))
		})
	}
}

func TestGrammar_SRD001_T5(t *testing.T) {
	check(t, []findCase{
		{"document", "see ADR-07.02.", []string{"ADR-07.02"}},
		{"section", "(SAD-1, §3.1)", []string{"SAD-1, §3.1"}},
		{"no space after the comma", "ADR-1,§3,item 2", []string{"ADR-1, §3, item 2"}},
		{"tab", "ADR-1,\t§3", []string{"ADR-1, §3"}},
		{"escaped sign", `"ADR-1, \u00a73.2; \u00A74"`, []string{"ADR-1, §3.2", "ADR-1, §4"}},
		{"appendix", "ADR-1, Appendix A", []string{"ADR-1, Appendix A"}},
		{"part of an appendix", "ADR-1, Appendix A.1.2.", []string{"ADR-1, Appendix A.1.2"}},
		{"item", "ADR-1, §3, item 4).", []string{"ADR-1, §3, item 4"}},
		{"item of an appendix", "ADR-1, Appendix B, item 4", []string{"ADR-1, Appendix B, item 4"}},
		{"one of items", "ADR-1, §3, items 4", []string{"ADR-1, §3, item 4"}},
		{"two items", "ADR-1, §3, items 1 and 3", []string{"ADR-1, §3, item 1", "ADR-1, §3, item 3"}},
		{"three items", "ADR-1, §3, items 1,2, and 3", []string{"ADR-1, §3, item 1", "ADR-1, §3, item 2", "ADR-1, §3, item 3"}},
		{"items without and", "ADR-1, §3, items 1, 2", []string{"ADR-1, §3, item 1", "ADR-1, §3, item 2"}},
		{"section after and", "ADR-1, §3, items 1 and 2, §4", []string{"ADR-1, §3, item 1", "ADR-1, §3, item 2", "ADR-1, §4"}},
		{"separators", "ADR-1, §1, §2; §3 and §4, and §5, item 1", []string{
			"ADR-1, §1", "ADR-1, §2", "ADR-1, §3", "ADR-1, §4", "ADR-1, §5, item 1",
		}},
		{"section after items", "ADR-1, §1, items 1, 2, §3 and Appendix A", []string{
			"ADR-1, §1, item 1", "ADR-1, §1, item 2", "ADR-1, §3", "ADR-1, Appendix A",
		}},
		{"number out of range", "ADR-1, §1, item 99999999999999999999", []string{
			"ADR-1, §1, item " + strconv.Itoa(math.MaxInt),
		}},
		{"empty file", "", []string{}},
	})
}

func TestIdentifier_SRD001_T5(t *testing.T) {
	for _, src := range []string{
		"SAD-001-links.md", "XADR-1", "9ADR-1", "-ADR-1", "_ADR-1", "ЖADR-1",
		"ADR-1_a", "ADR-1a", "ADR-1٢", "٢ADR-1", "adr-01", "SRD-001, §3", "ADR-NNN",
	} {
		assert.Empty(t, find(t, src), src)
	}

	assert.Equal(t, []string{"ADR-1"}, find(t, "ADR-1"))
	assert.Equal(t, []string{"ADR-1", "ADR-2"}, find(t, "½ADR-1 ADR-2½"))
	assert.Equal(t, []string{"ADR-1.2", "SAD-3"}, find(t, "ADR-1.2./SAD-3."))
}

func TestProblems_SRD001_T5(t *testing.T) {
	tests := map[string][]string{
		"ADR-1 [version]": {
			"ADR-1 v.2", "ADR-1 v.1.1, §3", "ADR-1, v2", "ADR-1 (v.2)", "ADR-1,v.2",
		},
		"ADR-1, §3.1 [range]": {
			"ADR-1, §3.1 – §3.4", "ADR-1, §3.1 - §3.4", "ADR-1, §3.1- §3.4", "ADR-1, §3.1\t-§3.4",
			"ADR-1, §3.1-3.2", "ADR-1, §3.1–3.2", "ADR-1, §3.1–§3.2",
			"ADR-1, §1 and §3.1–3.2",
		},
		"ADR-1, Appendix A.1 [range]":   {"ADR-1, Appendix A.1-2", "ADR-1, Appendix A.1 – §4"},
		"ADR-1, §3, item 1 [range]":     {"ADR-1, §3, items 1–3", "ADR-1, §3, item 1-3", "ADR-1, §3, item 1 - §4"},
		"ADR-1, §3, item 2 [range]":     {"ADR-1, §3, items 1, 2-3 and 7"},
		"ADR-1, §3, item 1 [item list]": {"ADR-1, §3, item 1, 2", "ADR-1, §3, item 1 and 2", "ADR-1, §3, item 1, and 2"},
		"ADR-1, §3, item 2 [item list]": {
			"ADR-1, §3, items 1 and 2, 3 and 4", "ADR-1, §3, items 1 and 2 and 3",
			"ADR-1, §3, items 1, and 2,\n// 3",
		},
		"ADR-1 [missing comma]": {
			"ADR-1 §3", "ADR-1§3", "ADR-1 §", "ADR-1 § 3", "ADR-1 Appendix A",
			"// ADR-1 Appendix\n// A", "// ADR-1\n// §",
		},
	}

	for want, sources := range tests {
		for _, src := range sources {
			assert.Equal(t, []string{want}, find(t, src), src)
		}
	}
}

func TestExplanation_SRD001_T5(t *testing.T) {
	check(t, []findCase{
		{"other word", "ADR-1, §3.2, policy rule 7", []string{"ADR-1, §3.2"}},
		{"case of a word", "ADR-1, §3, Item 2", []string{"ADR-1, §3"}},
		{"item without a number", "ADR-1, §3, item numbers", []string{"ADR-1, §3"}},
		{"item without a space", "ADR-1, §3, item2", []string{"ADR-1, §3"}},
		{"row without a space", "ADR-1, §4, rows", []string{"ADR-1, §4"}},
		{"word after Appendix", "ADR-1, Appendix Above", []string{"ADR-1"}},
		{"Appendix at the end", "ADR-1, Appendix ", []string{"ADR-1"}},
		{"Appendix without a space", "ADR-1, AppendixA", []string{"ADR-1"}},
		{"dash", "ADR-1, §3 – 2 attempts", []string{"ADR-1, §3"}},
		{"word with v", "ADR-1 value, ADR-2 v.x", []string{"ADR-1", "ADR-2"}},
		{"other document", "ADR-1, §3 and ADR-2, §1; SRD-3, §4", []string{"ADR-1, §3", "ADR-2, §1"}},
		{"document after a semicolon", "ADR-1, §3; ADR-02, §1", []string{"ADR-1, §3", "ADR-02, §1"}},
		{"word after Appendix without a comma", "ADR-1 Appendix Above", []string{"ADR-1"}},
		{"place after an explanation", "ADR-1, §3 (new); §4", []string{"ADR-1, §3"}},
		{"and at the end", "ADR-1, §3, items 1 and", []string{"ADR-1, §3, item 1"}},
	})
}

func TestRowName_SRD001_T5(t *testing.T) {
	check(t, []findCase{
		{"name", "ADR-1, §4, row STRUCT-KIND).", []string{"ADR-1, §4, row STRUCT-KIND"}},
		{"longest name", "ADR-1, §4, row Gate G0 is", []string{"ADR-1, §4, row Gate G0"}},
		{"shorter name", "ADR-1, §4, row Gate G1", []string{"ADR-1, §4, row Gate"}},
		{"name with a comma", "ADR-1, §4, row a, b", []string{"ADR-1, §4, row a, b"}},
		{"sign in a name", `ADR-1, §4, row \u00a72 text`, []string{"ADR-1, §4, row §2 text"}},
		{"place after a row", "ADR-1, §4, row Gate; §5", []string{"ADR-1, §4, row Gate", "ADR-1, §5"}},
		{"part of a word", "ADR-1, §4, row Gates; §5\nx", []string{"ADR-1, §4, row [Gates; §5]"}},
		{"digit after a name", "ADR-1, §4, row Gate2", []string{"ADR-1, §4, row [Gate2]"}},
		{"rows of another document", "ADR-2, §4, row Gate", []string{"ADR-2, §4, row [Gate]"}},
		{"no-break space before a name", "ADR-1, §4, row \u00a0Gate \t\r\n", []string{"ADR-1, §4, row [\u00a0Gate]"}},
		{"unknown section", "ADR-1, §5, row Gate", []string{"ADR-1, §5, row [Gate]"}},
		{"nothing after an unknown name", "ADR-1, §4, row and §5", []string{"ADR-1, §4, row [and §5]"}},
		{"reference in the rest", "ADR-1, §4, row No, ADR-2", []string{"ADR-1, §4, row [No, ADR-2]", "ADR-2"}},
	})
}

func TestLongestRowName_SRD001_T5(t *testing.T) {
	names := []string{"Gate", "Gate G0", "Gate G"}

	for range names {
		names = append(names[1:], names[0])

		for _, order := range [][]string{names, reversed(names)} {
			refs, err := Find([]byte("ADR-1, §4, row Gate G0"), forms,
				func(string, string) []string { return order })
			require.NoError(t, err)
			require.Len(t, refs, 1)
			assert.Equal(t, "Gate G0", refs[0].Place.Row, order)
		}
	}
}

func reversed(names []string) []string {
	names = slices.Clone(names)
	slices.Reverse(names)

	return names
}

// TestPlace_SRD001_T5 compares whole values: the notation of a place does not
// show an invalid kind.
func TestPlace_SRD001_T5(t *testing.T) {
	section := design.Place{Kind: design.KindSection, Section: "3"}
	item := design.Place{Kind: design.KindItem, Section: "3", Item: 2}
	row := design.Place{Kind: design.KindRow, Section: "4", Row: "Gate"}
	noRow := design.Place{Kind: design.KindRow, Section: "4"}

	for src, want := range map[string]Reference{
		"ADR-1":                   {},
		"ADR-1, §3":               {Place: &section},
		"ADR-1, §3-4":             {Place: &section, Problem: Range},
		"ADR-1, §3, item 2":       {Place: &item},
		"ADR-1, §3, item 2-3":     {Place: &item, Problem: Range},
		"ADR-1, §3, item 2, 3":    {Place: &item, Problem: ItemList},
		"ADR-1, §4, row Gate":     {Place: &row},
		"ADR-1, §4, row Gates\nx": {Place: &noRow, RowText: "Gates"},
		"ADR-1 v.2":               {Problem: Version},
		"ADR-1 §3":                {Problem: MissingComma},
	} {
		want.ID, want.Line = "ADR-1", 1

		refs, err := Find([]byte(src), forms, rowsOf)
		require.NoError(t, err)
		assert.Equal(t, []Reference{want}, refs, src)
	}
}

func TestContinuation_SRD001_T6(t *testing.T) {
	want := []string{
		"ADR-1, §1, item 1", "ADR-1, §1, item 2", "ADR-1, §1, item 3",
		"ADR-1, Appendix A",
		"ADR-1, §4, row Gate G0",
	}
	text := "ADR-1, §1, items 1, 2, and 3 and Appendix A; §4, row Gate G0"

	require.Equal(t, want, find(t, text))

	for _, marker := range []string{
		"", "///", "//!", "//", "/**", "/*", "*", "#", "--", ";", "%", "<!--",
	} {
		for i := range text {
			if text[i] != ' ' {
				continue
			}

			for _, eol := range []string{"\n", " \r\n"} {
				src := "\n\n" + text[:i] + eol + "\t " + marker + " " + text[i+1:]
				assert.Equal(t, want, find(t, src), src)
			}
		}

		every := strings.ReplaceAll(text, " ", "\n"+marker+" ")
		refs, err := Find([]byte("\n\n"+every), forms, rowsOf)
		require.NoError(t, err)
		require.Len(t, refs, len(want))

		for _, r := range refs {
			assert.Equal(t, 3, r.Line, every)
		}
	}
}

func TestLine_SRD001_T6(t *testing.T) {
	refs, err := Find([]byte("ADR-1 SAD-1-a\nADR-2,\n// §1\n\nADR-3 ADR-4"), forms, rowsOf)
	require.NoError(t, err)

	lines := []string{}
	for _, r := range refs {
		lines = append(lines, fmt.Sprint(r.ID, ":", r.Line))
	}

	assert.Equal(t, []string{"ADR-1:1", "ADR-2:2", "ADR-3:5", "ADR-4:5"}, lines)
}

func TestContinuationEnd_SRD001_T6(t *testing.T) {
	check(t, []findCase{
		{"empty line", "// ADR-1,\n\n// §3", []string{"ADR-1"}},
		{"line with a marker only", "// ADR-1,\n// \n// §3", []string{"ADR-1"}},
		{"marker only, CRLF", "// ADR-1,\r\n//\r\n// §3", []string{"ADR-1"}},
		{"end of the file", "// ADR-1,\n//", []string{"ADR-1"}},
		{"marker only after row", "// ADR-1, §4, row\n//", []string{"ADR-1, §4"}},
		{"empty line after row", "// ADR-1, §4, row\n\n// Gate", []string{"ADR-1, §4"}},
		{"version after a marker", "// ADR-1\n// v.2", []string{"ADR-1 [version]"}},
		{"code instead of a version", "// ADR-1\nv2 := 3", []string{"ADR-1"}},
		{"code after a list", "// ADR-1, §3, items 1 and 2,\n3", []string{"ADR-1, §3, item 1", "ADR-1, §3, item 2"}},
		{"code instead of an item", "// ADR-1, §3, item 1,\n2", []string{"ADR-1, §3, item 1"}},
		{"comma missing without a marker", "ADR-1\n§3", []string{"ADR-1"}},
		{"bare break inside an appendix", "ADR-1 Appendix\nA", []string{"ADR-1"}},
		{"number after a dash with spaces", "ADR-1, §3.1 - 3 attempts, ADR-1, §3.1- 3 attempts, ADR-1, §3.1 -3", []string{"ADR-1, §3.1", "ADR-1, §3.1", "ADR-1, §3.1"}},
		{"dash on the next line", "// ADR-1, §3\n// - §4", []string{"ADR-1, §3"}},
		{"range after a bare break", "ADR-1,\n§3-4", []string{"ADR-1, §3"}},
		{"marker after a bare break", "ADR-1,\n§3, item\n// 1, 2", []string{"ADR-1, §3, item 1"}},
	})
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	_, err := Find([]byte("ADR-1"), forms, nil)
	require.EqualError(t, err, "Find: nil rows")

	_, err = Find([]byte("ADR-1"), nil, rowsOf)
	assert.EqualError(t, err, "Find: nil forms")
}
