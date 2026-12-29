package criteria

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

func scope(t *testing.T, text string) design.Scope {
	t.Helper()

	s, err := design.ParseScope(text, forms)
	require.NoError(t, err)

	return s
}

// unreferenced returns the list after the references of the files.
func unreferenced(t *testing.T, text string, files ...string) string {
	t.Helper()

	c := read(t, "", retries)
	list, err := c.List(scope(t, text))
	require.NoError(t, err)

	for _, file := range files {
		refs, err := c.References([]byte(file), false)
		require.NoError(t, err)
		list.Add(refs)
	}

	return list.String()
}

func TestUnreferenced_SRD003_T7(t *testing.T) {
	const (
		one  = "ADR-1, §1, item 1: no reference\n"
		two  = "ADR-1, §1, item 2: no reference\n"
		none = one + two + "\n"
	)

	for file, want := range map[string]string{
		"":                             none,
		"ADR-1, §1, item 1":            two + "\n",
		"**ADR-1**, §1, item `2`":      one + "\n",
		"ADR-1, §1, items 1 and 2":     "",
		"ADR-1, §1":                    none, // The section around the items.
		"ADR-1":                        none,
		"ADR-2, §1, item 1":            none,
		"ADR-1, §2, item 1":            none,
		"ADR-1, §1, items 1-2":         none,
		"ADR-1 v.2, §1, item 1":        none,
		"ADR-1 §1, item 1":             none,
		"ADR-1, §1, item 1b":           none,
		"ADR-1, Appendix A, item 1":    none,
		"ADR-1, §1, item 1 ADR-1 v. 1": two + "\n",
	} {
		assert.Equal(t, want, unreferenced(t, "§1, items", file), file)
	}

	assert.Empty(t, unreferenced(t, "§1, items", "ADR-1, §1, item 2", "ADR-1, §1, item 1"))
	assert.NotContains(t, unreferenced(t, "sections", "ADR-1, §1"), "ADR-1, §1: ")
	assert.Contains(t, unreferenced(t, "sections", "ADR-1, §1, item 1"), "ADR-1, §1: no reference\n")
	assert.Equal(t, `ADR-1, §2, row Gate: no reference
ADR-1, §2, row Twice: the place is ambiguous, refer to the section
ADR-1, §3: the place is ambiguous, refer to the document

`, unreferenced(t, "rows", "ADR-1, §2, row Twice ADR-1, §3"))
	assert.Equal(t, "ADR-1, §2, item 3: the place is ambiguous, refer to the section\n\n", unreferenced(t, "§2, items"))
}

func TestEmptyScope_SRD003_T8(t *testing.T) {
	c := read(t, "", retries)

	for text, want := range map[string]string{
		"§9, rows":          "ADR-1, §9: no such section",
		"§3, items":         "ADR-1, §3: the place is ambiguous, refer to the document",
		"§1,  rows":         "nothing to list in ADR-1: §1,  rows",
		"§1, sections":      "nothing to list in ADR-1: §1, sections",
		"Appendix B, items": "ADR-1, Appendix B: no such section",
	} {
		_, err := c.List(scope(t, text))
		require.EqualError(t, err, want)
	}
}

func TestListParameters_SRD003_T9(t *testing.T) {
	var c *Criteria
	_, err := c.List(scope(t, "rows"))
	require.EqualError(t, err, "Criteria.List: nil criteria")

	_, err = read(t, retries, "").List(scope(t, "rows"))
	require.EqualError(t, err, "Criteria.List: no new version")

	_, err = read(t, "", retries).List(design.Scope{})
	require.EqualError(t, err, "Criteria.List: Document.List: empty scope")

	var list *List
	list.Add(nil)
	assert.Empty(t, list.String())
}
