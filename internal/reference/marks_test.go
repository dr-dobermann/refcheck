package reference

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// checkAll compares the result of every text with the one it stands under.
func checkAll(t *testing.T, tests map[string][]string) {
	t.Helper()

	for want, sources := range tests {
		for _, src := range sources {
			assert.Equal(t, strings.Split(want, " | "), find(t, src), src)
		}
	}
}

// marked has references with all kinds of points and problems. A "|" is a boundary
// of two tokens.
var marked = map[string][]string{
	"ADR-1|,| |§1|,| |items| |1|,| |2| |and| |3|;| |Appendix| |A.2| |and| |§4|,| |row| Gate G0": {
		"ADR-1, §1, item 1", "ADR-1, §1, item 2", "ADR-1, §1, item 3", "ADR-1, Appendix A.2", "ADR-1, §4, row Gate G0",
	},
	"ADR-1| |v.2|,| |§1":            {"ADR-1 [version]"},
	"ADR-1|,| |(|v.2|)":             {"ADR-1 [version]"},
	"ADR-1|,| |§1|/|§2":             {"ADR-1, §1 [slash]"},
	"ADR-1|,| |§1| |-| |§2":         {"ADR-1, §1 [range]"},
	"ADR-1|,| |§1|,| |§x":           {"ADR-1, §1 [no number]"},
	"ADR-1|,| |item| |4":            {"ADR-1 [no section]"},
	"ADR-1|,| |§9":                  {"ADR-1, §9"},
	"ADR-1|,| |§1|-|2":              {"ADR-1, §1 [range]"},
	"ADR-1|,| |§1|,| |item| |1|.|6": {"ADR-1, §1, item 1 [nested item]"},
	"ADR-1|,| |§1|;| |and| |§2":     {"ADR-1, §1 [missing comma]"},
	"ADR-1|,| |§1| |(|and| |§2":     {"ADR-1, §1 [missing comma]"},
}

func TestMarks_SRD003_T1(t *testing.T) {
	for text, want := range marked {
		parts := strings.Split(text, "|")
		require.Equal(t, want, find(t, strings.Join(parts, "")))

		for _, mark := range []string{"`", "*", "**", "[", "]", "](x.md)", "][x]", "`](x.md)**", "**[`", `](x.md "a b")`} {
			for i := 1; i < len(parts); i++ {
				src := strings.Join(parts[:i], "") + mark + strings.Join(parts[i:], "")
				if strings.Contains(src, "](v.2)") {
					continue // The address of a link.
				}

				assert.Equal(t, want, find(t, src), src)
			}

			if every := strings.Join(parts, mark); !strings.Contains(every, "](") || strings.Contains(mark, "](") {
				assert.Equal(t, want, find(t, every), every)
			}
		}
	}
}

// Italics may open before every token that starts with a letter, a digit or "§",
// and close at every later boundary.
func TestItalics_SRD003_T1(t *testing.T) {
	for text, want := range marked {
		parts := strings.Split(text, "|")

		for i := 1; i < len(parts); i++ {
			before, token := strings.Join(parts[:i], ""), parts[i]
			if (cursor{src: []byte(token)}).atWord() == strings.HasPrefix(token, "§") || isWord(rune(before[len(before)-1])) {
				continue
			}

			for j := i + 1; j <= len(parts); j++ {
				src := before + "_" + strings.Join(parts[i:j], "") + "_" + strings.Join(parts[j:], "")
				assert.Equal(t, want, find(t, src), src)
			}
		}
	}
}

// The address of a link may have parentheses.
func TestAddress_SRD003_T1(t *testing.T) {
	deep := strings.Repeat("(", 40) + strings.Repeat(")", 40)

	checkAll(t, map[string][]string{
		"ADR-1, §9": {
			"[ADR-1](docs/rules(v2).md), §9", "[ADR-1](a(b(c)d)(e)), §9", "[ADR-1](()), §9", "[ADR-1](), §9", "[ADR-1][x], §9",
			// Without a pair the address ends at the first closing one.
			"[ADR-1](a(b.md), §9", "[ADR-1](a(b(c.md), §9 (x)",
		},
		"ADR-1, §4, row Gate | ADR-1, §9": {"ADR-1, §4, row [Gate](a(b).md), §9"},
		"ADR-1":                           {"[ADR-1](a(b\n).md), §9", "[ADR-1](x) y), §9", "[ADR-1](" + deep + "), §9"},
	})
}

// The time does not grow with the square of the length: a text that is 8 times
// longer would take 64 times longer.
func TestLongRuns_SRD003_T1(t *testing.T) {
	const (
		length   = 500
		times    = 8
		limit    = 24
		attempts = 10
	)

	measure := func(before, run string, length int) time.Duration {
		src := before + strings.Repeat(run, length/len(run)) + "§"
		start := time.Now()

		find(t, src)

		return time.Since(start)
	}

	for _, run := range []string{
		"`", "*", "[", "]", "_", "(", ")", "/", ",", ";", ":", "-", "–", " ", "\n", "\\",
		"`_", "_*", "[_", "_ ", "](", "](_", "][", "*/", "and ", "\n* ", "\n// ",
	} {
		for _, before := range []string{"ADR-1", "ADR-1, §1", "ADR-1, §1, item 1", "ADR-1, §4, row Gate", "ADR-1, §4, row "} {
			linear := false

			// Another program can slow down one attempt.
			for i := 0; i < attempts && !linear; i++ {
				short := measure(before, run, length)
				linear = measure(before, run, length*times) < limit*short
			}

			assert.True(t, linear, "%s and a run of %q", before, run)
		}
	}
}

func TestMarksAfterMarker_SRD003_T1(t *testing.T) {
	for _, marker := range []string{"///", "//!", "//", "/**", "/*", "*", "#", "--", ";", "%", "<!--"} {
		for _, point := range []string{"**§3**", "`§3`", "_§3_", "[§3](x.md)"} {
			src := "ADR-1,\n" + marker + " " + point
			assert.Equal(t, []string{"ADR-1, §3"}, find(t, src), src)
		}
	}
}

// Marks split a number in two: the reference would name another section.
func TestSplitNumber_SRD003_T1(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1, §2 [attached]":            {"ADR-1, **§2**.3", "ADR-1, §2**.3**", "ADR-1, §2.**3**", "ADR-1, §2.`3`", "ADR-1, _§2_.3"},
		"ADR-1, Appendix A [attached]":    {"ADR-1, Appendix A**.2**", "ADR-1, Appendix **A**.2", "ADR-1, Appendix A.**2**"},
		"ADR-1, §1, item 1 [nested item]": {"ADR-1, §1, item 1**.6**", "ADR-1, §1, item `1`.6", "ADR-1, §1, item 1.**6**"},
		"ADR-1, §2":                       {"ADR-1, **§2**.", "ADR-1, **§2**. 3 attempts", "ADR-1, §2.**x**", "ADR-1, **§2**..3"},
		"ADR-1, §1, item 1":               {"ADR-1, §1, item **1**. 6"},
	})
}

func TestMarksOfText_SRD003_T1(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1, §9": {
			"**ADR-1**, §9", "[ADR-1](x.md), §9", "[`ADR-1`](x.md), §9", "[**ADR-1**](x.md), §9", "[[ADR-1]], §9",
			"ADR-1, `§9`", "ADR-1, _§9_", "ADR-1, __§9__", "ADR-1, _**§9**_", "ADR-1, _`§9`_", "ADR-1, [§9](x.md#s)",
			"ADR-1, _§9_, see", "**ADR-1, §9**.", "ADR-1, §9* x", "ADR-1, §9]", `ADR-1, _\u00a79_`,
		},
		"ADR-1, Appendix Z": {"ADR-1, Appendix `Z`", "ADR-1, `Appendix Z`", "ADR-1, Appendix _Z_"},
		"ADR-1, §2.2 [attached]": {
			"ADR-1, §2.2**B**", "ADR-1, §2.2`x`", "ADR-1, §2.2_", "ADR-1, §2.2_, §3", "ADR-1, §2.2_§3", "ADR-1, §2.2_x_", "ADR-1, _§2.2_x",
			"_see ADR-1, §2.2_",
		},
		"ADR-1 [no number]":                {"ADR-1, §`3`", "ADR-1, §**3**"},
		"ADR-1":                            {"_ADR-2_ ADR-1", "ADR-1** x", "ADR-1](x.md", "[ADR-1](x\n// y), §9", "ADR-1, _x_"},
		"ADR-1, §2 [slash]":                {"ADR-1, **§2**/§3", "ADR-1, §2/`§3`", "ADR-1, **§2**/**§3**", "ADR-1, *§2*/*§3*", "ADR-1, *§2*/§3"},
		"ADR-1, §4, row Gate | ADR-1, §5":  {"ADR-1, _§4, row Gate_, §5", "ADR-1, §4, _row Gate_; §5"},
		"ADR-1, §1, item 1 | ADR-1, §2":    {"ADR-1, _§1, item 1_ and _§2_"},
		"ADR-1, §3":                        {"// ADR-1,\n// **§3**", "ADR-1,\n* §3", "/* ADR-1,\n * **§3** */", "// ADR-1, §3,\n// * §4", "// ADR-1, §3\n// * §4"},
		"ADR-1, §1, item 1 [item list]":    {"ADR-1, §1, item **1**, **2**"},
		"ADR-1, §1, item 1 [nested item]":  {"ADR-1, §1, item **1.6**"},
		"ADR-1, §1, item 1 [range]":        {"ADR-1, §1, items `1`-`3`"},
		"ADR-1, §4, row Gate [no section]": {"ADR-1, §4, row `Gate`; `item 1`"},
	})
}

// The end of a comment is no mark and a second slash no separator.
func TestCommentEnd_SRD003_T1(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1, §1": {
			"f(/* ADR-1, §1 */ 3)", "/* ADR-1, §1 */ §2", "/*ADR-1, §1*/ row := 1", "x // ADR-1, §1 // row count",
			"ADR-1, §1 // 3", "ADR-1, §1 //§2", "/* ADR-1, §1 */, §2",
		},
		"ADR-1":               {"/* ADR-1 */ row := 1", "/* ADR-1 */, §1", "ADR-1 // §1", "ADR-1: // §1"},
		"ADR-1, §4, row Gate": {"/* ADR-1, §4, row Gate */ 3", "/*ADR-1, §4, row Gate*/ row x"},
	})
}

func TestEndOfReference_SRD003_T1(t *testing.T) {
	for _, before := range []string{"ADR-1", "ADR-1, §1", "ADR-1, §1, item 1", "ADR-1, §4, row Gate"} {
		for _, end := range []string{
			" // ", " */ ", "\n */ ", "\n*/ ", "\n **/ ", "\r\n\t*/ ", "\n*/", "\n// - ", "\n * * ", "\n// – ", "\n// — ",
		} {
			for _, after := range []string{"3", "§3", "row := 1", "item 1", "/ 3", "Appendix A"} {
				for _, comma := range []string{"", ","} {
					src := before + comma + end + after
					assert.Equal(t, []string{before}, find(t, src), src)
				}
			}
		}
	}
}

func TestRowMarks_SRD003_T2(t *testing.T) {
	names := []string{
		"R-1", "Gate", "Gate G0", "Type check of Gate G3", "_id", "a*b", "STRUCT_KIND", "x|y", "see §3", "a/b", "2*3", "23", `c\d`,
	}

	for text, want := range map[string]string{
		"`R-1`": "R-1", "**`R-1`**": "R-1", "_R-1_": "R-1", "__R-1__": "R-1", "[R-1](x.md)": "R-1", "[`R-1`](x.md)": "R-1",
		"*R-1*": "R-1", "R-1*": "R-1", "R-1]": "R-1",
		"Type check of `Gate G3`": "Type check of Gate G3", "Type **check** of Gate** **G3": "Type check of Gate G3",
		"`Gate` G0": "Gate G0", "`Gate G0`": "Gate G0", "`Gate` G1": "Gate", "`Gate   G0`": "Gate G0", "`Gate\n// G0`": "Gate G0",
		"`_id`": "_id", "_id": "_id", "`a*b`": "a*b", "a**b": "a*b", "2*3": "2*3", "2`3`": "23",
		"`STRUCT_KIND`": "STRUCT_KIND", `STRUCT\_KIND`: "STRUCT_KIND", `x\|y`: "x|y", `c\d`: "c\\d",
		"see `§3`": "see §3", `see \u00a73`: "see §3", "a/b*/ x": "a/b",
		"_Gate": "Gate",
		// None of the names.
		"STRUCTKIND": "", "R_-1": "", "R-1_": "", "`R-1`s": "", "R-1_x": "", "_R-1_x": "", `\R-1`: "", "[R-1](x)2": "", "~R-1": "",
		"a*/b": "", "__id_": "", "`": "", "Ga[te]": "",
	} {
		refs, err := Find([]byte("ADR-1, §1, row "+text), forms, func(string, string) []string { return names })
		require.NoError(t, err)

		require.Len(t, refs, 1, text)
		assert.Equal(t, want, refs[0].Place.Row, text)
	}
}

// The end of a comment at the start of a line is no part of a name.
func TestRowCommentEnd_SRD003_T2(t *testing.T) {
	for text, want := range map[string]string{
		"a\n * / b": "a / b", "a\n */ b": "a", "a\n **/ b": "a", "a\n***/ b": "a",
	} {
		refs, err := Find([]byte("ADR-1, §1, row "+text), forms, func(string, string) []string { return []string{"a", "a / b"} })
		require.NoError(t, err)
		require.Len(t, refs, 1, text)
		assert.Equal(t, want, refs[0].Place.Row, text)
	}
}

func TestEqualRowNames_SRD003_T2(t *testing.T) {
	for _, names := range [][]string{{"A*B", "A`B"}, {"A`B", "A*B"}} {
		refs, err := Find([]byte("ADR-1, §1, row A*`B"), forms, func(string, string) []string { return names })
		require.NoError(t, err)
		require.Len(t, refs, 1)
		assert.Equal(t, names[0], refs[0].Place.Row)
	}
}

// fits tells whether the name can be read at the start of the text if any marks
// are left out: a "_" only before the name, and after it if one stood before.
func fits(text, name string, started, opened bool) bool {
	if name == "" {
		rest := strings.TrimLeft(text, "`*")
		if opened {
			rest = strings.TrimLeft(text, "`*_")
		}

		return rest == "" || !strings.ContainsAny(rest[:1], "ab_")
	}

	if text == "" {
		return false
	}

	if text[0] == name[0] && fits(text[1:], name[1:], true, opened) {
		return true
	}

	switch text[0] {
	case '`', '*':
		return fits(text[1:], name, started, opened)
	case '_':
		return !started && fits(text[1:], name, false, true)
	default:
		return false
	}
}

func TestRandomRowNames_SRD003_T2(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // The texts of a test.
	text := func(letters string, most int) string {
		b := make([]byte, 1+random.IntN(most))
		for i := range b {
			b[i] = letters[random.IntN(len(letters))]
		}

		return string(b)
	}

	matches := 0

	for range 50_000 {
		name := text("ab", 1) + strings.TrimSpace(text("ab*_`", 3))
		src := text("ab`*_.", 8)
		want := fits(src, name, false, false)

		_, got := rowName(cursor{src: []byte(src)}, name)
		require.Equal(t, want, got, "%q in %q", name, src)

		if got {
			matches++
		}
	}

	assert.Greater(t, matches, 300)
}

func TestGap_SRD003_T3(t *testing.T) {
	pairs := []struct{ before, last string }{
		{"ADR-1", "ADR-1"}, {"ADR-1, §2", "ADR-1, §2"}, {"ADR-1, Appendix A", "ADR-1, Appendix A"},
		{"ADR-1, §2, item 1", "ADR-1, §2, item 1"}, {"ADR-1, §2, items 1 and 3", "ADR-1, §2, item 3"},
		{"ADR-1, §4, row Gate", "ADR-1, §4, row Gate"},
	}
	gaps := []string{
		" ", " (", "(", ": ", ":", " — ", "—", ", (", "; (", " and (", " (and ", " — and ", ", : ", " **(**", "\n// ", "\n// (", " (\n// ",
	}
	points := []string{"§3", "Appendix B", "item 4", "items 4", "row Gate", "§x", "**§3**"}

	for _, pair := range pairs {
		for _, gap := range gaps {
			for _, point := range points {
				src := pair.before + gap + point
				assert.Equal(t, []string{pair.last + " [missing comma]"}, find(t, src), src)
			}
		}
	}
}

func TestGapExamples_SRD003_T3(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1 [missing comma]": {
			"ADR-1/§2", "ADR-1 – §2", "ADR-1 - §2", "ADR-1/item 2", "ADR-1 / row x", "ADR-1:§2", "ADR-1, (§2)",
			"ADR-1, -§2", "**ADR-1** §2",
		},
		"ADR-1, §1 [missing comma]": {"ADR-1, **§1**§2", "ADR-1, §1; and §2", "ADR-1, §1, and (§2)", "ADR-1, §1; _and_ §2", "ADR-1, §1, _and_ (§2)", "ADR-1, §1 (/§2)"},
		// Another character ends the reference.
		"ADR-1, §2": {
			"(see ADR-1, §2), §4", "ADR-1, §2. §4", "| ADR-1, §2 | §4 |", `"ADR-1, §2", "§4"`, "ADR-1, §2 (see §4)", "ADR-1, §2 ~ §4",
			"ADR-1, §2 (4)", "ADR-1, §2 (item)", "ADR-1, §2 (rows)", "ADR-1, §2: 3", "ADR-1, §2 andrew item 3", "ADR-1, §2 androw x", "ADR-1, §2 _ §4",
			"ADR-1, §2 — ADR", "ADR-1, §2 (", "ADR-1, §2 and",
			// A break without a marker, a second break and a list item.
			"ADR-1, §2\n§4", "ADR-1, §2 (\n§4)", "ADR-1, §2 item\n3", "// ADR-1, §2 (\n// (\n// §4", "// ADR-1, §2\n//\n// §4",
			"// ADR-1, §2\n// - §4", "// ADR-1, §2:\n// – §4", "// ADR-1, §2\n// — §4", "# ADR-1, §2\n# * §4",
		},
		"ADR-1":                 {"ADR-1: Appendix layout", "ADR-1: rows", "ADR-1: Rules", "ADR-1 (x) §2", "ADR-1: 2"},
		"ADR-1 | ADR-2, §1":     {"ADR-1 (ADR-2, §1)", "ADR-1: ADR-2, §1", "ADR-1/ADR-2, §1"},
		"ADR-1, §2 [range]":     {"ADR-1, §2 **–** §3"},
		"ADR-1, §2 | ADR-1, §3": {"ADR-1, §2, and §3", "ADR-1, §2 **and** §3"},
	})
}

// An appendix has a letter: with a number it names nothing.
func TestAppendixNumber_SRD003_T3(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1 [no letter]":     {"ADR-1, Appendix 1", "ADR-1, Appendix 12.3", "ADR-1, `Appendix` **1**", "// ADR-1, Appendix\n// 1", "ADR-1, _Appendix 1_"},
		"ADR-1, §2 [no letter]": {"ADR-1, §2, Appendix 1", "ADR-1, §2 and Appendix 1", "ADR-1, §2; Appendix 1, §3"},
		"ADR-1 [missing comma]": {"ADR-1 Appendix 1", "ADR-1 (Appendix 1)", "ADR-1: Appendix 1"},
		"ADR-1, §2 [slash]":     {"ADR-1, §2/Appendix 1"},
		"ADR-1":                 {"ADR-1, Appendix", "ADR-1, Appendix x1", "ADR-1, Appendix1", "ADR-1, Appendix\n1", "ADR-1, appendix 1", "ADR-1, Appendix -1"},
	})
}

// A "*" at the start of a line can start a list item of Markdown, so a break
// before it ends a gap. A separator goes over it.
func TestStarLine_SRD003_T3(t *testing.T) {
	checkAll(t, map[string][]string{
		"ADR-1": {
			"* See ADR-1\n* §2 describes", "ADR-1\n  * §2", "ADR-1\r\n* §2", "ADR-1:\n* §2", "ADR-1\n* v2 of it", "ADR-1\n* Appendix 1",
			"see ADR-1\n**§2** describes", "ADR-1\n*§2*",
		},
		"ADR-1, §1":                     {"* ADR-1, §1\n* §2", "ADR-1, §1 (\n * §2)", "ADR-1, §1\n\t* item 1", "ADR-1, §1\n* row x"},
		"ADR-1, §1, item 1":             {"* ADR-1, §1, item 1\n* §2"},
		"ADR-1, §4, row Gate":           {"* ADR-1, §4, row Gate\n* §2"},
		"ADR-1, §1 | ADR-1, §2":         {"/* ADR-1, §1,\n * §2 */", "/* ADR-1, §1 and\n * §2 */", "/* ADR-1, §1\n * and §2 */"},
		"ADR-1, §1 [no section]":        {"/* ADR-1, §1;\n * item 1 */"},
		"ADR-1 [missing comma]":         {"/* ADR-1 §2\n * x */", "// ADR-1\n// §2", "// ADR-1\n// *§2*", "/// ADR-1\n/// §2", "# ADR-1\n# §2"},
		"ADR-1, §1, item 1 [item list]": {"/* ADR-1, §1, item 1,\n * 2 */"},
		"ADR-1 [version]":               {"// ADR-1\n// v.2"},
	})
}

// With an own form the identifier of a document can look like a point.
func TestGapBeforeID_SRD003_T3(t *testing.T) {
	own, err := design.NewForms(`(?:ADR-|§D)[0-9]+`, design.DefaultSection)
	require.NoError(t, err)

	refs, err := Find([]byte("ADR-1, §2 (§D3)"), own, rowsOf)
	require.NoError(t, err)
	require.Len(t, refs, 2)
	assert.Equal(t, None, refs[0].Problem)
	assert.Equal(t, "§D3", refs[1].ID)
}
