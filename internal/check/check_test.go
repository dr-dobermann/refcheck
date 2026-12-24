package check

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// retries is the document of most tests.
const retries = `# ADR-1: Retries

## 1. Policy

1. One.
2. Two.

## 2. Tables

| Name | Meaning |
|---|---|
| Gate | a |
| Twice | c |
| Twice | d |

3. A.

Text.

3. B.

## 3. Same

1. One.

| Name |
|---|
| Gate |

## 3. Same

## Appendix A. Fields

1. One.
`

// document parses a version of a document; an empty text gives none.
func document(t *testing.T, text string) *design.Document {
	t.Helper()

	if text == "" {
		return nil
	}

	doc, ok := design.Parse([]byte(text))
	require.True(t, ok)

	return doc
}

// messages checks one file and returns the messages.
func messages(t *testing.T, code, before, after string) []string {
	t.Helper()

	report, err := Run(Versions{Old: document(t, before), New: document(t, after)},
		[]File{{Path: "a.go", Content: []byte(code)}})
	require.NoError(t, err)

	found := []string{}
	for _, p := range report.Problems {
		found = append(found, p.Message)
	}

	return found
}

func TestVersions_SRD001_T1(t *testing.T) {
	const (
		before = "# ADR-1: A\n\n## 1. Kept\n\n## 2. Removed\n"
		after  = "# ADR-1: A\n\n## 1. Kept\n\n## 3. Added\n"
		code   = "ADR-1\nADR-1, §1\nADR-1, §2\nADR-1, §3\nADR-1 v.1"
		gone   = "ADR-1: no such document"
		form   = "ADR-1: a reference must not contain a version"
	)

	assert.Equal(t, []string{"ADR-1, §2: no such section", form}, messages(t, code, before, after))
	assert.Equal(t, []string{"ADR-1, §2: no such section", form}, messages(t, code, "", after))
	assert.Equal(t, []string{gone, gone, gone, gone, form}, messages(t, code, before, ""))

	report, err := Run(Versions{New: document(t, after)}, nil)
	require.NoError(t, err)
	assert.Empty(t, report)
}

func TestMessages_SRD001_T7(t *testing.T) {
	for code, want := range map[string]string{
		"ADR-1 v.2, §1":             "ADR-1: a reference must not contain a version",
		"ADR-1, §1-2":               "ADR-1, §1: a range is not allowed, name every point",
		"ADR-1, §1, items 1-2":      "ADR-1, §1, item 1: a range is not allowed, name every point",
		"ADR-1, §1, item 1, 2":      `ADR-1, §1, item 1: write several items as "items 1 and 2"`,
		"ADR-1 §1":                  "ADR-1: a comma is required before the place",
		"ADR-1, §1.9":               "ADR-1, §1.9: no such section",
		"ADR-1, Appendix B":         "ADR-1, Appendix B: no such section",
		"ADR-1, §1, item 9":         "ADR-1, §1, item 9: no such item",
		"ADR-1, Appendix A, item 9": "ADR-1, Appendix A, item 9: no such item",
		"ADR-1, §2, row Gate G0 is": "ADR-1, §2, row Gate G0: no such row",
		"ADR-1, §2, row polciy). The": `ADR-1, §2, row: no row of the section matches ` +
			`"polciy). The"`,
		"// ADR-1, §2, row\n// No name": "ADR-1, §2, row: no row of the section matches the text on the next line",
		"ADR-1, §2, item 3":             "ADR-1, §2, item 3: the place is ambiguous, refer to the section",
		"ADR-1, §2, row Twice":          "ADR-1, §2, row Twice: the place is ambiguous, refer to the section",
		"ADR-1, §3":                     "ADR-1, §3: the place is ambiguous, refer to the document",
	} {
		before := strings.Replace(retries, "| Gate | a |", "| Gate | a |\n| Gate G0 | b |", 1)
		assert.Equal(t, []string{want}, messages(t, code, before, retries), code)
	}
}

func TestOrderOfConditions_SRD001_T7(t *testing.T) {
	const repeated = "ADR-1, §3: the place is ambiguous, refer to the document"

	for code, want := range map[string]string{
		"ADR-1, §9-10":           "ADR-1, §9: a range is not allowed, name every point",
		"ADR-1, §9, item 9":      "ADR-1, §9: no such section",
		"ADR-1, §9, row No":      "ADR-1, §9: no such section",
		"ADR-1, §3, item 1":      repeated,
		"ADR-1, §3, item 9":      repeated,
		"ADR-1, §3, row Gate":    repeated,
		"ADR-1, §3, row Nothing": repeated,
	} {
		assert.Equal(t, []string{want}, messages(t, code, "", retries), code)
	}

	for _, code := range []string{"ADR-1, §1, item 1", "ADR-1, §9, item 9", "ADR-1, §2, row No"} {
		assert.Equal(t, []string{"ADR-1: no such document"}, messages(t, code, retries, ""), code)
	}
}

func TestRowName_SRD001_T7(t *testing.T) {
	const prefix = "ADR-1, §2, row: no row of the section matches "

	limit := strings.Repeat("я", 40)

	for text, want := range map[string]string{
		"Gates":            `"Gates"`,
		limit:              `"` + limit + `"`,
		limit + "x":        `"` + limit + `…"`,
		`a "b"`:            `"a "b""`,
		"No, ADR-1, §1, x": `"No, ADR-1, §1, x"`,
	} {
		assert.Equal(t, []string{prefix + want}, messages(t, "// ADR-1, §2, row "+text, "", retries), text)
	}

	table := func(names ...string) string {
		return "# ADR-1: A\n\n## 2. B\n\n| N |\n|---|\n| " + strings.Join(names, " |\n| ") + " |\n"
	}

	// "Gate" alone is ambiguous here, so only the longest name is correct.
	twice := table("Gate", "Gate", "Gate G0")

	for _, code := range []string{"row Gate G0 is", "row Gate\n// G0 is", "row\n// Gate G0"} {
		assert.Empty(t, messages(t, "// ADR-1, §2, "+code, "", twice), code)
	}

	assert.Equal(t, []string{"ADR-1, §2, row Gate: the place is ambiguous, refer to the section"},
		messages(t, "ADR-1, §2, row Gate G1", "", twice))

	// The longest name may be that of the old version.
	removed := []string{"ADR-1, §2, row Gate G0: no such row"}
	assert.Equal(t, removed, messages(t, "ADR-1, §2, row Gate G0", table("Gate", "Gate G0"), table("Gate")))
	assert.Equal(t, removed, messages(t, "ADR-1, §2, row Gate G0", table("Gate G0"), table("Other")))

	// The longest name may also be that of the new version.
	assert.Empty(t, messages(t, "ADR-1, §2, row Gate G0", table("Gate"), twice))

	// A version where the section is repeated gives no names and hides none.
	repeated := table("Gate G0") + "\n## 2. C\n"
	assert.Empty(t, messages(t, "ADR-1, §2, row Gate G0", repeated, table("Gate")))
	assert.Equal(t, []string{"ADR-1, §2: the place is ambiguous, refer to the document"},
		messages(t, "ADR-1, §2, row Gate", table("Gate"), repeated))
}

func TestOtherDocuments_SRD001_T7(t *testing.T) {
	const code = "ADR-2 v.1; ADR-2, §1-2; SAD-1, §9; ADR-1.1, §2, row Gate; ADR-2, §2, row Gate, and §9-10"

	assert.Empty(t, messages(t, code, "", retries))
	assert.Empty(t, messages(t, code, retries, ""))

	// The rows of this document say nothing about a row of another one.
	named := "# ADR-1: A\n\n## 2. B\n\n| N |\n|---|\n| ADR-1, §9 |\n"
	assert.Equal(t, []string{"ADR-1, §9: no such section"},
		messages(t, "ADR-2, §2, row ADR-1, §9", "", named))
}

func TestCorrect_SRD001_T7(t *testing.T) {
	assert.Empty(t, messages(t, `
		// ADR-1; ADR-1, §1; ADR-1, §1, item 2; ADR-1, §1, items 1 and 2.
		// ADR-1, §2, row Gate, and §1; ADR-1, Appendix A, item 1.
		// ADR-1, §1,
		// item 2.
	`, "", retries))
	assert.Empty(t, messages(t, "", "", retries))
}

func TestOrder_SRD001_T8(t *testing.T) {
	files := []File{
		{Path: "z.go", Content: []byte("ADR-1, §9 ADR-1, §8\nADR-1, §7")},
		{Path: "b.go", Content: []byte("\n\nADR-1, §9\n\n\n\n\n\n\nADR-1, §8")},
		{Path: "z.go", Content: []byte("ADR-1, §9")},
	}

	const text = ": no such section"

	want := []Problem{
		{Path: "z.go", Line: 1, Message: "ADR-1, §9" + text},
		{Path: "z.go", Line: 1, Message: "ADR-1, §8" + text},
		{Path: "z.go", Line: 2, Message: "ADR-1, §7" + text},
		{Path: "b.go", Line: 3, Message: "ADR-1, §9" + text},
		{Path: "b.go", Line: 10, Message: "ADR-1, §8" + text},
		{Path: "z.go", Line: 1, Message: "ADR-1, §9" + text},
	}

	for range 2 {
		report, err := Run(Versions{New: document(t, retries)}, files)
		require.NoError(t, err)
		assert.Equal(t, want, report.Problems)
	}
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	one, two := document(t, "# ADR-1: A"), document(t, "# ADR-2: A")

	_, err := Run(Versions{}, nil)
	assert.EqualError(t, err, "Run: invalid versions: neither an old nor a new version")

	_, err = Run(Versions{Old: one, New: two}, nil)
	assert.EqualError(t, err, "Run: invalid versions: the old version is ADR-1, the new one is ADR-2")

	_, err = Run(Versions{New: one}, []File{{Path: "a.go"}, {}})
	assert.EqualError(t, err, "Run: empty path of file 2")

	_, err = Run(Versions{Old: &design.Document{}, New: one}, nil)
	assert.EqualError(t, err, "Run: invalid versions: the old version has no identifier")

	_, err = Run(Versions{New: &design.Document{}}, nil)
	assert.EqualError(t, err, "Run: invalid versions: the new version has no identifier")
}
