package reference

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

func TestLetters_SRD002_T2(t *testing.T) {
	check(t, []findCase{
		{"end of the text", "ADR-1, §2.13b", []string{"ADR-1, §2.13b"}},
		{"every level", "ADR-1, §2a, §2.13b, §2.13b.1e and §2a.3b.4c", []string{
			"ADR-1, §2a", "ADR-1, §2.13b", "ADR-1, §2.13b.1e", "ADR-1, §2a.3b.4c",
		}},
		{"appendix", "ADR-1, Appendix A.2b and Appendix B.1.2c", []string{
			"ADR-1, Appendix A.2b", "ADR-1, Appendix B.1.2c",
		}},
		{"period", "ADR-1, §2.13b. Next", []string{"ADR-1, §2.13b"}},
		{"period and a letter", "ADR-1, §2.13.b", []string{"ADR-1, §2.13"}},
		{"separators", "ADR-1, §2b, §3c; §4d and §5e", []string{
			"ADR-1, §2b", "ADR-1, §3c", "ADR-1, §4d", "ADR-1, §5e",
		}},
		{"item", "ADR-1, §2.13b, item 4.", []string{"ADR-1, §2.13b, item 4"}},
		{"explanation", "ADR-1, §2.13b: text", []string{"ADR-1, §2.13b"}},
		{"bracket", "(ADR-1, §2.13b)", []string{"ADR-1, §2.13b"}},
		{"escaped sign", `"ADR-1, \u00a72.13b\n"`, []string{"ADR-1, §2.13b"}},
		{"dash and words", "ADR-1, §2.13b - 3 attempts", []string{"ADR-1, §2.13b"}},
	})
}

func TestProblems_SRD002_T3(t *testing.T) {
	for want, sources := range map[string][]string{
		"ADR-1, §2.13b [range]": {
			"ADR-1, §2.13b-§2.13d", "ADR-1, §2.13b - §2.13d", "ADR-1, §2.13b–2.13d",
		},
		"ADR-1, §1 [range]":            {"ADR-1, §1 - §x", "ADR-1, §1 – item 3", "ADR-1, §1-item 3"},
		"ADR-1, §1, item 1 [range]":    {"ADR-1, §1, item 1 – item 9", "ADR-1, §1, item 1-row Gate"},
		"ADR-1, §4, row Gate [range]":  {"ADR-1, §4, row Gate - §9", "ADR-1, §4, row Gate-§2.13", "ADR-1, §4, row Gate – Appendix A", "ADR-1, §4, row Gate – row X"},
		"ADR-1, Appendix A [range]":    {"ADR-1, Appendix A – Appendix C"},
		"ADR-1, §2.13z [attached]":     {"ADR-1, §2.13zz", "ADR-1, §1 and §2.13zz"},
		"ADR-1, §2.13 [attached]":      {"ADR-1, §2.13B", "ADR-1, §2.13_", "ADR-1, §2.13б", "ADR-1, §2.13٢"},
		"ADR-1, §2.13b [attached]":     {"ADR-1, §2.13b1", "ADR-1,\n§2.13b1"},
		"ADR-1, Appendix A [attached]": {"ADR-1, Appendix AB", "ADR-1, Appendix AÄ", "ADR-1, Appendix A2", "ADR-1, Appendix A_"},
		"ADR-1, §1, item 1 [attached]": {
			"ADR-1, §1, item 1b", "ADR-1, §1, item 1_", "ADR-1, §1, items 1st and 2", "ADR-1,\n§1, item 1b",
		},
		"ADR-1, §1, item 2 [attached]":    {"ADR-1, §1, items 1 and 2b"},
		"ADR-1, §1, item 1 [nested item]": {"ADR-1, §1, item 1.6", "ADR-1, §1, items 1.2 to", "ADR-1, §1, item 1.6b", "ADR-1,\n§1, item 1.6"},
		"ADR-1, §2.2 [slash]": {
			"ADR-1, §2.2/§2.3", "ADR-1, §2.2 / 2.3", "ADR-1, §2.2/2.3", "ADR-1, §2.2 /§2.3", `ADR-1, §2.2/\u00a72.3`,
			"ADR-1, §2.2/§x", "ADR-1, §2.2/Appendix A", "ADR-1, §2.2/item 3", "ADR-1, §2.2/items 3", "ADR-1, §2.2/row X",
			"ADR-1, §1, §2.2/§2.3",
		},
		"ADR-1, Appendix A [slash]":     {"ADR-1, Appendix A/§2"},
		"ADR-1, §1, item 1 [slash]":     {"ADR-1, §1, item 1/2", "ADR-1, §1, item 1 / §2"},
		"ADR-1, §4, row Gate [slash]":   {"ADR-1, §4, row Gate/§5"},
		"ADR-1 [no number]":             {"ADR-1, §abc", "ADR-1, § 3", "ADR-1, §", "// ADR-1,\n// §x", `ADR-1, \u00a7x`},
		"ADR-1, §1 [no number]":         {"ADR-1, §1, §x", "ADR-1, §1; §x", "ADR-1, §1 and §x"},
		"ADR-1, §1, item 2 [no number]": {"ADR-1, §1, items 1 and 2, §x"},
		"ADR-1 [no section]": {
			"ADR-1, item 4", "ADR-1, items 4 and 5", "ADR-1, row Gate", "// ADR-1,\n// item 4", "ADR-1,item 4",
		},
		"ADR-1, §1 [no section]":           {"ADR-1, §1 and item 9", "ADR-1, §1; item 9", "ADR-1, §1; row Gate"},
		"ADR-1, §1, item 1 [no section]":   {"ADR-1, §1, item 1; item 2", "ADR-1, §1, item 1, item 2", "ADR-1, §1, item 1 and row Gate"},
		"ADR-1, §4, row Gate [no section]": {"ADR-1, §4, row Gate and item 1"},
	} {
		for _, src := range sources {
			assert.Equal(t, []string{want}, find(t, src), src)

			// The same after a break with a comment marker, at every space where a
			// break may stand.
			marked := strings.ReplaceAll(src, ", ", ",\n// ")
			assert.Equal(t, []string{want}, find(t, marked), marked)
		}
	}
}

// After a break without a marker the text may be code, but not what is attached
// to a number that belongs to the reference.
func TestBareBreak_SRD002_T3(t *testing.T) {
	for src, want := range map[string]string{
		"ADR-1,\n§2.13zz":        "ADR-1, §2.13z [attached]",
		"ADR-1,\n§1, item 1b":    "ADR-1, §1, item 1 [attached]",
		"ADR-1,\n§1, item 1.6":   "ADR-1, §1, item 1 [nested item]",
		"ADR-1,\n§2.2/§2.3":      "ADR-1, §2.2",
		"ADR-1,\n§2.2-§2.3":      "ADR-1, §2.2",
		"ADR-1,\n§2.2 - item 3":  "ADR-1, §2.2",
		"ADR-1,\n§abc":           "ADR-1",
		"ADR-1,\nitem 4":         "ADR-1",
		"ADR-1, §1,\nrow Gate/2": "ADR-1, §1, row [Gate/2]",
	} {
		assert.Equal(t, []string{want}, find(t, src), src)
	}
}

func TestExplanation_SRD002_T3(t *testing.T) {
	check(t, []findCase{
		{"slash and a word", "ADR-1, §2.2/see, ADR-1, §2.2 / item", []string{"ADR-1, §2.2", "ADR-1, §2.2"}},
		{"slash and a document", "ADR-1, §2.2/ADR-2, §1", []string{"ADR-1, §2.2", "ADR-2, §1"}},
		{"slash at the end", "ADR-1, §2.2/", []string{"ADR-1, §2.2"}},
		{"comment end", "ADR-1, §2.2 */", []string{"ADR-1, §2.2"}},
		{"word after an appendix", "ADR-1, Appendix Above", []string{"ADR-1"}},
		{"item without a number", "ADR-1, item numbers; ADR-1, §1; items of", []string{"ADR-1", "ADR-1, §1"}},
		{"rows", "ADR-1, rows of", []string{"ADR-1"}},
		{"item after a period", "ADR-1, §1, item 4. Next", []string{"ADR-1, §1, item 4"}},
		{"sign after a bare break", "ADR-1,\n§x", []string{"ADR-1"}},
		{"item after a bare break", "ADR-1,\nitem 4", []string{"ADR-1"}},
		{"slash after a bare break", "ADR-1,\n§1/2", []string{"ADR-1, §1"}},
		{"sign without an identifier", "§2.13zz", []string{}},
	})
}

func TestRowEnd_SRD002_T3(t *testing.T) {
	assert.Equal(t, []string{"ADR-1, §4, row [Gate_x]"}, find(t, "ADR-1, §4, row Gate_x"))
	assert.Equal(t, []string{"ADR-1, §4, row Gate"}, find(t, "ADR-1, §4, row Gate-2 and more"))

	// An identifier inside the name of a row starts no other reference.
	refs, err := Find([]byte("ADR-1, §4, row ADR-1, §99"), forms,
		func(string, string) []string { return []string{"ADR-1, §99"} })
	require.NoError(t, err)
	require.Len(t, refs, 1)
	assert.Equal(t, "ADR-1, §99", refs[0].Place.Row)
}

func TestForms_SRD002_T5(t *testing.T) {
	refs := func(id, section, src string) []string {
		t.Helper()

		f, err := design.NewForms(id, section)
		require.NoError(t, err)

		defer func(old *design.Forms) { forms = old }(forms)
		forms = f

		return find(t, src)
	}

	assert.Equal(t, []string{"RFC/12, §1.2"}, refs(`(RFC)/([0-9]+)`, design.DefaultSection, "ADR-1 RFC/12, §1.2 xRFC/1"))
	assert.Equal(t, []string{"ADR-1, §2.13 [attached]"}, refs(design.DefaultID, `[0-9]+(?:\.[0-9]+)*`, "ADR-1, §2.13b"))
	assert.Equal(t, []string{"ADR-1, §R1", "ADR-1, §R2"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1 and §R2"))
	assert.Equal(t, []string{"ADR-1 [no number]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §1"))
	assert.Equal(t, []string{"ADR-1, §R1 [range]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1-§R2"))
	assert.Equal(t, []string{"ADR-1, §R1 [range]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1-R2"))
	assert.Equal(t, []string{"ADR-1, §R1 [slash]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1/R2"))
	assert.Equal(t, []string{"ADR-1, §R1, item 1 [slash]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1, item 1/2"))
	assert.Equal(t, []string{"ADR-1, §R1, item 1 [range]"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1, items 1-3"))
	assert.Equal(t, []string{"ADR-1, §2", "ADR-2, §1"}, refs(design.DefaultID, `[0-9]+|[A-Z]+`, "ADR-1, §2/ADR-2, §1"))
	assert.Equal(t, []string{"§D1, §2", "§D2, §1"}, refs(`§D[0-9]`, design.DefaultSection, "§D1, §2/§D2, §1"))
	assert.Equal(t, []string{"§D1, §2", "§D2, §1"}, refs(`§D[0-9]`, design.DefaultSection, "§D1, §2 - §D2, §1"))
	assert.Equal(t, []string{"ADR-1, §2 [slash]"}, refs(design.DefaultID, `[0-9]+|[A-Z]+`, "ADR-1, §2/ADR-2x"))
	assert.Equal(t, []string{"ADR-1, §2 [slash]", "ADR-2"}, refs(design.DefaultID, design.DefaultSection, "ADR-1, §2/§3, see ADR-2"))
	assert.Equal(t, []string{"ADR-1, §2 [range]", "ADR-2"}, refs(design.DefaultID, design.DefaultSection, "ADR-1, §2-§3, see ADR-2"))
	assert.Equal(t, []string{"ADR-1, §99"}, refs(`(?:\SX/)?ADR-[0-9]+`, design.DefaultSection, "aềX/ADR-1, §99"))
	assert.Equal(t, []string{"ADR-1, §2 [slash]"}, refs(design.DefaultID, `[0-9]+|[A-Z]+`, "ADR-1, §2/AB"))
	assert.Equal(t, []string{"ADR-1, §99"}, refs(`(?:\SX/)?ADR-[0-9]+`, design.DefaultSection, "aéX/ADR-1, §99"))
	assert.Equal(t, []string{"ADR-1, §R1"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, §R1 - R2 says"))
	assert.Equal(t, []string{"ADR-1, §9"}, refs(`(?:[a-z]+/)?ADR-[0-9]+`, design.DefaultSection, "my-doc/ADR-1, §9"))
	assert.Equal(t, []string{"ADR-1, Appendix A.R1"}, refs(design.DefaultID, `R[0-9]`, "ADR-1, Appendix A.R1"))
	assert.Empty(t, refs(`\b`, design.DefaultSection, "ADR-1"))
}

// A long text that is no identifier takes time in proportion to its length: with
// a search from each of its characters this test would run for a long time.
func TestLongName_SRD002_T5(t *testing.T) {
	own, err := design.NewForms(`[0-9]+`, design.DefaultSection)
	require.NoError(t, err)

	src := "x" + strings.Repeat("1", 1<<18) + "\n12, §3"
	refs, err := Find([]byte(src), own, func(string, string) []string { return nil })
	require.NoError(t, err)
	require.Len(t, refs, 1)
	assert.Equal(t, 2, refs[0].Line)
}
