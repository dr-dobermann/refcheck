package design

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compare compares two texts of one document and returns the changes as
// "place" or "place removed".
func compare(t *testing.T, before, after string) (Difference, []string) {
	t.Helper()

	diff, err := Compare(parse(t, before), parse(t, after))
	require.NoError(t, err)

	places := []string{}

	for _, c := range diff.Changes {
		place := c.Place.String()
		if c.Removed {
			place += " removed"
		}

		places = append(places, place)
	}

	return diff, places
}

const ladder = `## 1. One

Intro.

1. First.
2. Second.

   * nested

| N | V |
|---|---|
| a | 1 |
| b | 2 |

### 1.1. Inner

Deep.

## Notes

Loose.

## Appendix A. Fields

### A.1. Part

1. Field.
`

func TestCompare_SRD001_T3(t *testing.T) {
	for name, c := range map[string]struct {
		before, after string
		want          []string
	}{
		"nothing":               {"", "", nil},
		"item":                  {"First.", "New.", []string{"§1, item 1"}},
		"nested list":           {"* nested", "* other", []string{"§1, item 2"}},
		"row":                   {"| a | 1 |", "| a | 9 |", []string{"§1, row a"}},
		"header of a table":     {"| N | V |", "| N | W |", []string{"§1"}},
		"text of a section":     {"Intro.", "Other.", []string{"§1"}},
		"title of a section":    {"1. One", "1. Uno", []string{"§1"}},
		"inner section":         {"Deep.", "Deeper.", []string{"§1.1"}},
		"appendix":              {"Appendix A. Fields", "Appendix A. Names", []string{"Appendix A"}},
		"item of an appendix":   {"Field.", "Other.", []string{"Appendix A.1, item 1"}},
		"outside the sections":  {"Loose.", "Other.", nil},
		"item removed":          {"2. Second.\n\n   * nested\n", "", []string{"§1", "§1, item 2 removed"}},
		"row removed":           {"| a | 1 |\n", "", []string{"§1", "§1, row a removed"}},
		"row renamed":           {"| a | 1 |", "| c | 1 |", []string{"§1", "§1, row a removed"}},
		"inner section removed": {"### 1.1. Inner\n\nDeep.\n", "", []string{"§1", "§1.1 removed"}},
		"item added":            {"   * nested\n", "   * nested\n3. Third.\n", []string{"§1"}},
		"item inserted": {
			"1. First.", "1. Zero.\n2. First.",
			[]string{"§1", "§1, item 1", "§1, item 2"},
		},
		"rows moved":  {"| a | 1 |\n| b | 2 |", "| b | 2 |\n| a | 1 |", []string{"§1"}},
		"level moved": {"### 1.1. Inner", "## 1.1. Inner", []string{"§1", "§1.1"}},
	} {
		if c.want == nil {
			c.want = []string{}
		}

		diff, places := compare(t, ladder, strings.Replace(ladder, c.before, c.after, 1))
		assert.Equal(t, c.want, places, name)
		assert.Equal(t, len(c.want) > 0, diff.Document, name)
	}
}

func TestCompareEqual_SRD001_T3(t *testing.T) {
	for name, c := range map[string][2]string{
		"line breaks":                     {"1. one two\n   three", "1. one\n   two three"},
		"spaces":                          {"one   two", "one two"},
		"tab":                             {"one two", "one\ttwo"},
		"two versions":                    {"See ADR-7 v.1, ADR-8 v.1.", "See ADR-7 v.2, ADR-8 v.3."},
		"windows line ends":               {"one\ntwo", "one\r\ntwo"},
		"first number of a list":          {"1. a\n2. b", "1. a\n1. b"},
		"width of a table":                {"| N | V |\n|---|---|\n| a | b |", "| N   | V |\n|:----|--:|\n| a   | b |"},
		"table in an item":                {"1. a\n\n   | N | V |\n   |---|---|\n   | a | b |", "1. a\n\n   | N | V |\n   |:--|--:|\n   | a | b |"},
		"version":                         {"See ADR-7.2 v.1.0, §3.", "See ADR-7.2 v.2, §3."},
		"version added":                   {"See ADR-7.2, §3.", "See ADR-7.2 v.2, §3."},
		"version after a comma":           {"See SAD-7, §3.", "See SAD-7, v2.1.0, §3."},
		"version in brackets":             {"See (ADR-7 (v.1)).", "See (ADR-7 (v.2.1))."},
		"open bracket":                    {"See ADR-7 (v.1, §3).", "See ADR-7 (v.2, §3)."},
		"version in brackets added":       {"See ADR-7, §3.", "See ADR-7 (v.2), §3."},
		"comma before a bracket":          {"See ADR-7, §3.", "See ADR-7, (v.2), §3."},
		"comma, one bracket":              {"See ADR-7, (v.1, §3).", "See ADR-7, (v.2, §3)."},
		"version at the start of an item": {"1. ADR-7 v.1.", "1. ADR-7 v.2."},
		"character that is no digit":      {"½ADR-7 v.1", "½ADR-7 v.2"},
		"version on a new line":           {"See ADR-7 v.1.", "See ADR-7\nv.2."},
	} {
		_, places := compare(t, "## 1. A\n\n"+c[0]+"\n", "## 1. A\n\n"+c[1]+"\n")

		assert.Empty(t, places, name)
	}
}

func TestCompareDifferent_SRD001_T3(t *testing.T) {
	for name, c := range map[string][2]string{
		"identifier":                   {"See ADR-7 v.1.", "See ADR-8 v.1."},
		"version of something":         {"Format v.1.", "Format v.2."},
		"section after a version":      {"See ADR-7 v.1, §3.", "See ADR-7 v.1, §4."},
		"bracket that stays":           {"See (ADR-7 v.1).", "See (ADR-7 v.1."},
		"dashes in a row":              {"| N | V |\n|---|---|\n|  | - |", "| N | V |\n|---|---|\n|  | -- |"},
		"identifier in a word":         {"XADR-7 v1", "XADR-7 v2"},
		"identifier in a name":         {"a_ADR-7 v1 b-ADR-7 v1", "a_ADR-7 v1 b-ADR-7 v2"},
		"no-break space":               {"one two", "one\u00a0two"},
		"words that look like an item": {"[item 1]", "1. New"},
		"dashes in code":               {"```\n|---|\n```", "```\n|----|\n```"},
		"heading without a number":     {"### Notes\n\ntext", "### Remarks\n\ntext"},
		"text under such a heading":    {"### Notes\n\ntext", "### Notes\n\nother"},
		"bulleted list":                {"* one", "* two"},
		"quote":                        {"> 1. one", "> 1. two"},
		"row without a name":           {"| N | V |\n|---|---|\n|  | a |", "| N | V |\n|---|---|\n|  | b |"},
		"joined words":                 {"one two", "onetwo"},
		"case":                         {"must", "MUST"},
		"text before and in code":      {"a\n\n    b", "a\n\n    c"},
	} {
		_, places := compare(t, "## 1. A\n\n"+c[0]+"\n", "## 1. A\n\n"+c[1]+"\n")
		assert.Equal(t, []string{"§1"}, places, name)
	}
}

// A file may end without a line break, also inside a table.
func TestCompareEnd_SRD001_T3(t *testing.T) {
	_, places := compare(t, "## 1. A\n\n| N |\n|---|", "## 1. A\n\n| N |\n|:--|")
	assert.Empty(t, places)

	_, places = compare(t, "## 1. A\n\n1. x", "## 1. A\n\n1. x\n")
	assert.Empty(t, places)
}

// Numbers and names that become repeated, or stop being repeated.
func TestCompareAmbiguous_SRD001_T3(t *testing.T) {
	const (
		one   = "## 1. A\n\n1. x\n"
		twice = "## 1. A\n\n1. x\n\ntext\n\n1. y\n"
	)

	// The item is no point in one of the versions, so only the section differs.
	_, places := compare(t, one, twice)
	assert.Equal(t, []string{"§1"}, places)

	_, places = compare(t, twice, one)
	assert.Equal(t, []string{"§1"}, places)

	// The text of an item that cannot be named belongs to the section.
	_, places = compare(t, twice, strings.Replace(twice, "1. y", "1. z", 1))
	assert.Equal(t, []string{"§1"}, places)

	// The same for the rows of a table.
	const (
		row1 = "## 1. A\n\n| N | V |\n|---|---|\n| a | x |\n"
		row2 = row1 + "| `a` | y |\n"
	)

	for _, pair := range [][2]string{{row1, row2}, {row2, row1}, {row2, strings.Replace(row2, "y", "z", 1)}} {
		_, places = compare(t, pair[0], pair[1])
		assert.Equal(t, []string{"§1"}, places, pair)
	}

	// A repeated inner section belongs to the one around it, but the unique
	// section inside it is a point.
	inner := "## 1. A\n\n### 1.1. B\n\nb\n\n#### 1.1.1. C\n\nc\n\n### 1.1. D\n\nd\n"
	_, places = compare(t, inner, strings.Replace(inner, "\nd\n", "\ne\n", 1))
	assert.Equal(t, []string{"§1"}, places)

	diff, places := compare(t, inner, strings.Replace(inner, "\nc\n", "\ne\n", 1))
	assert.Equal(t, []string{"§1.1.1"}, places)
	assert.True(t, diff.Changes[0].Affects(sec("1")))
	assert.False(t, diff.Changes[0].Affects(sec("1.1")))

	// Repeated sections of the highest level belong to nothing.
	top := "## 1. A\n\na\n\n## 1. B\n\nb\n"
	diff, places = compare(t, top, strings.Replace(top, "\nb\n", "\nc\n", 1))
	assert.Empty(t, places)
	assert.False(t, diff.Document)

	// A removed point after one that has become ambiguous is not lost.
	_, places = compare(t, "## 1. A\n\na\n\n## 2. Gone\n", top)
	assert.Equal(t, []string{"§2 removed"}, places)

	// A section that was repeated is not a new one.
	diff, places = compare(t, top, "## 1. A\n\na\n")
	assert.Empty(t, places)
	assert.False(t, diff.Document)
}

func TestCompareDocument_SRD001_T3(t *testing.T) {
	diff, places := compare(t, "## 1. A\n", "## 1. A\n\n## 2. B\n")
	assert.Empty(t, places)
	assert.True(t, diff.Document)

	diff, places = compare(t, "text\n", "other\n\n1. item\n")
	assert.Empty(t, places)
	assert.False(t, diff.Document)
}

func TestCompareOrder_SRD001_T3(t *testing.T) {
	section := func(numbers string) string {
		var b strings.Builder
		for _, n := range strings.Fields(numbers) {
			number, text, _ := strings.Cut(n, "=")
			b.WriteString("## " + number + ". T\n\n" + text + "\n\n")
		}

		return b.String()
	}

	_, places := compare(t, section("1 2 3 4=a 5 6"), section("4=b 1=new 5 7"))
	assert.Equal(t, []string{"§4", "§1", "§2 removed", "§3 removed", "§6 removed"}, places)

	_, places = compare(t, section("1 2 3=a"), section("3=b"))
	assert.Equal(t, []string{"§1 removed", "§2 removed", "§3"}, places)
}

func TestCompareTexts_SRD001_T3(t *testing.T) {
	const before = "\n## 1. A\n\nText.\n\n1. one\n   more\n\n2) x\n\n| N |\n|---|\n| a |\n|  |\n\n### 1.1. B\n\n## 2. C\n\nGone.\n\n\n"

	diff, places := compare(t, before, "## 1. A\n\nNew.\n\n1. two\n")
	require.Equal(t, []string{"§1", "§1, item 1", "§1, item 2 removed", "§1, row a removed", "§1.1 removed", "§2 removed"}, places)

	assert.Equal(t, "## 1. A\n\nText.\n\n[item 1]\n[item 2]\n| N |\n|---|\n[row a]\n|  |\n\n[§1.1]", diff.Changes[0].Old)
	assert.Equal(t, "## 1. A\n\nNew.\n\n[item 1]", diff.Changes[0].New)
	assert.Equal(t, "one\n   more", diff.Changes[1].Old)
	assert.Equal(t, "two", diff.Changes[1].New)
	assert.Equal(t, "x", diff.Changes[2].Old)
	assert.Empty(t, diff.Changes[2].New)
	assert.Equal(t, "| a |", diff.Changes[3].Old)
	assert.Equal(t, "### 1.1. B", diff.Changes[4].Old)
	assert.Equal(t, "## 2. C\n\nGone.", diff.Changes[5].Old)
}

func TestAffects_SRD001_T3(t *testing.T) {
	const text = "## 1. A\n\n### 1.1. B\n\n1. x\n2. y\n\n| N |\n|---|\n| a |\n\n### 1.2. C\n\n## 2. D\n"

	all := []Place{
		sec("1"), sec("1.1"), sec("1.2"), sec("2"), item("1.1", 1), item("1.1", 2), row("1.1", "a"),
	}

	for change, want := range map[[2]string][]Place{
		{"1. x", "1. z"}:       {sec("1"), sec("1.1"), item("1.1", 1)},
		{"| a |", "| `a` |"}:   {sec("1"), sec("1.1"), row("1.1", "a")},
		{"1.1. B", "1.1. Z"}:   {sec("1"), sec("1.1")},
		{"## 1. A", "## 1. Z"}: {sec("1")},
		{"### 1.2. C", ""}:     {sec("1"), sec("1.2")},
	} {
		after := strings.Replace(text, change[0], change[1], 1)

		diff, _ := compare(t, text, after)
		require.NotEmpty(t, diff.Changes, change)

		last, affected := diff.Changes[len(diff.Changes)-1], []Place{}

		for _, place := range all {
			if last.Affects(place) {
				affected = append(affected, place)
			}
		}

		assert.Equal(t, want, affected, change)
	}

	// Only the fields that the kind uses count.
	diff, _ := compare(t, "## 1. A\n\n1. x\n\ny\n", "## 1. B\n\n1. z\n\ny\n")
	require.Len(t, diff.Changes, 2)
	assert.True(t, diff.Changes[0].Affects(Place{Kind: KindSection, Section: "1", Item: 7, Row: "r"}))
	assert.True(t, diff.Changes[1].Affects(Place{Kind: KindItem, Section: "1", Item: 1, Row: "r"}))

	diff, _ = compare(t, "## 1. A\n\n| N |\n|---|\n| r |\n", "## 1. A\n\n| N |\n|---|\n| `r` |\n")
	require.Len(t, diff.Changes, 1)
	assert.True(t, diff.Changes[0].Affects(Place{Kind: KindRow, Section: "1", Item: 7, Row: "r"}))

	// The sections around the point count in both versions.
	diff, _ = compare(t, "## 1. A\n\n### 3.1. B\n\nx\n\n## 2. C\n", "## 1. A\n\n## 2. C\n\n### 3.1. B\n\ny\n")
	require.Len(t, diff.Changes, 3)
	assert.True(t, diff.Changes[2].Affects(sec("1")))
	assert.True(t, diff.Changes[2].Affects(sec("2")))
}

func TestCompareInvalidParameters_SRD001_T9(t *testing.T) {
	doc := parse(t, "")
	other, err := Parse([]byte("# ADR-99: Other"), forms)
	require.NoError(t, err)

	for _, none := range []*Document{nil, {}} {
		_, err := Compare(none, doc)
		assert.EqualError(t, err, "Compare: no old version")
		_, err = Compare(doc, none)
		assert.EqualError(t, err, "Compare: no new version")
	}

	_, err = Compare(doc, other)
	assert.EqualError(t, err, "Compare: the old version is "+doc.ID()+", the new one is ADR-99")
}
