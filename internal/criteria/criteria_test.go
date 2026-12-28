package criteria

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
	"github.com/dr-dobermann/refcheck/internal/reference"
)

// forms are the default forms.
var forms = func() *design.Forms {
	f, err := design.NewForms(design.DefaultID, design.DefaultSection)
	if err != nil {
		panic(err)
	}

	return f
}()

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

// read derives the criteria from two texts. An empty one is not given.
func read(t *testing.T, before, after string) *Criteria {
	t.Helper()
	t.Chdir(t.TempDir())

	c, err := Read(version(t, "old.md", before), version(t, "new.md", after), forms)
	require.NoError(t, err)

	return c
}

// version writes a version of the document and returns its path.
func version(t *testing.T, path, text string) string {
	t.Helper()

	if text == "" {
		return ""
	}

	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))

	return path
}

// messages returns the problems of the references in the text.
func messages(t *testing.T, code, before, after string) []string {
	t.Helper()

	c := read(t, before, after)

	refs, err := c.References([]byte(code), false)
	require.NoError(t, err)

	found := []string{}

	for _, ref := range refs {
		message, err := c.Problem(ref)
		require.NoError(t, err)

		if message != "" {
			found = append(found, message)
		}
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

	assert.Empty(t, read(t, "", after).Changes())
}

func TestMessages_SRD001_T7(t *testing.T) {
	for code, want := range map[string]string{
		"ADR-1 v.2, §1":             "ADR-1: a reference must not contain a version",
		"ADR-1, §1-2":               "ADR-1, §1: a range is not allowed, name every point",
		"ADR-1, §1, items 1-2":      "ADR-1, §1, item 1: a range is not allowed, name every point",
		"ADR-1, §1, item 1, 2":      `ADR-1, §1, item 1: write several items as "items 1 and 2"`,
		"ADR-1 §1":                  "ADR-1: a comma is required right before the place",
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

func TestAppendixNumber_SRD003_T3(t *testing.T) {
	assert.Equal(t, []string{`ADR-1: a letter is required right after "Appendix"`}, messages(t, "// ADR-1, Appendix 1", "", retries))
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

func TestChanges_SRD001_T3(t *testing.T) {
	const before = "# ADR-1: A\n\n## 1. B\n\n1. One.\n\n## 2. C\n"

	changes := read(t, before, strings.Replace(before[:len(before)-len("## 2. C\n")], "One", "Two", 1)).Changes()
	require.Len(t, changes, 3)

	texts := []Change{
		{Point: "ADR-1, §1, item 1", Old: "One.", New: "Two."},
		{Point: "ADR-1, §2", Old: "## 2. C", Removed: true},
		{Point: "ADR-1"},
	}
	affected := map[string][]bool{
		"ADR-1":             {false, false, true},
		"ADR-1, §1":         {true, false, false},
		"ADR-1, §1, item 1": {true, false, false},
		"ADR-1, §2":         {false, true, false},
		"ADR-1, §3":         {false, false, false},
		"ADR-1 v.1":         {false, false, false},
		"ADR-1, §1-2":       {false, false, false},
		"ADR-2":             {false, false, false},
		"ADR-2, §1":         {false, false, false},
	}

	for i, change := range changes {
		for text, want := range affected {
			refs, err := reference.Find([]byte(text), forms, func(string, string) []string { return nil })
			require.NoError(t, err)
			assert.Equal(t, want[i], change.Affects(refs[0], false), "%s: %s", change.Point, text)
			// In the document itself its name is affected by nothing (SRD-003, §3.4).
			assert.Equal(t, want[i] && text != "ADR-1", change.Affects(refs[0], true), "%s: %s", change.Point, text)
		}

		assert.Equal(t, texts[i], Change{Point: change.Point, Old: change.Old, New: change.New, Removed: change.Removed})
	}

	assert.Empty(t, read(t, before, before).Changes())
	assert.Empty(t, read(t, before, "").Changes())
}

func TestUnreadable_SRD001_T1(t *testing.T) {
	t.Chdir(t.TempDir())
	version(t, "one.md", "# ADR-1: A")
	version(t, "two.md", "# ADR-2: A")
	version(t, "notes.md", "# Notes")

	for _, c := range []struct{ before, after, want string }{
		{"absent.md", "one.md", "open absent.md: "},
		{"one.md", "absent.md", "open absent.md: "},
		{"notes.md", "", "notes.md: not a design document"},
		{"", "notes.md", "notes.md: not a design document"},
		{"one.md", "two.md", "two different documents: one.md is ADR-1, two.md is ADR-2"},
	} {
		got, err := Read(c.before, c.after, forms)
		assert.ErrorContains(t, err, c.want)
		assert.Nil(t, got)
	}
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	_, err := Read("", "", forms)
	require.EqualError(t, err, "Read: neither an old nor a new version")

	_, err = Read("a.md", "", nil)
	assert.EqualError(t, err, "Read: nil forms")

	var c *Criteria

	_, err = c.Problem(reference.Reference{ID: "ADR-1"})
	assert.EqualError(t, err, "Criteria.Problem: nil criteria")

	_, err = c.References(nil, false)
	assert.EqualError(t, err, "Criteria.References: nil criteria")
	assert.Nil(t, c.Changes())
	assert.Nil(t, c.RowNames("ADR-1", "1"))
}

// In the new version itself the identifier of the title is no reference.
func TestTitle_SRD003_T5(t *testing.T) {
	const text = "See ADR-1.\n\nADR-2: x\n\n# ADR-1: V2 of ADR-1\n"

	c := read(t, "", text)

	for own, want := range map[bool][]int{true: {1, 3, 5}, false: {1, 3, 5, 5}} {
		refs, err := c.References([]byte(text), own)
		require.NoError(t, err)

		lines := make([]int, 0, len(refs))
		for _, ref := range refs {
			lines = append(lines, ref.Line)
		}

		assert.Equal(t, want, lines)
	}

	// The text has changed since the document was read.
	refs, err := c.References([]byte("ADR-1"), true)
	require.NoError(t, err)
	assert.Len(t, refs, 1)
}
