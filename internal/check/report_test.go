package check

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	before = `# ADR-1: A

## 1. One

1. First.
2. Second.

### 1.1. Inner

Old text.

## 2. Two

Gone.

## 3. Three

Same.
`
	after = `# ADR-1: A

## 1. One

1. First.
2. Changed.

### 1.1. Inner

New text.

More.

## 3. Three

Same.
`
)

// reported checks the files, given as path and content in turn. The empty line
// at the end of every report is left out if there is one report.
func reported(t *testing.T, before, after string, files ...string) string {
	t.Helper()

	r := rules(t, before, after)
	paths := []string{}

	for i := 0; i < len(files); i += 2 {
		require.NoError(t, os.WriteFile(files[i], []byte(files[i+1]), 0o600))
		paths = append(paths, files[i])
	}

	var out strings.Builder

	_, err := Run(r, paths, Options{Reports: &out, Failures: log.Default()})
	require.NoError(t, err)

	if len(paths) == 1 {
		return strings.TrimSuffix(out.String(), "\n")
	}

	return out.String()
}

const (
	item = "ADR-1, §1, item 2: changed\n- Second.\n+ Changed.\n"
	// inner has an empty line in the texts.
	inner   = "ADR-1, §1.1: changed\n- ### 1.1. Inner\n-\n- Old text.\n+ ### 1.1. Inner\n+\n+ New text.\n+\n+ More.\n"
	removed = "ADR-1, §2: removed\n- ## 2. Two\n-\n- Gone.\n"
	whole   = "ADR-1: changed\n"
)

func TestGroups_SRD001_T8(t *testing.T) {
	for name, c := range map[string]struct{ code, want string }{
		"item":                 {"ADR-1, §1, item 2", item + "  a:1\n"},
		"neighbour":            {"ADR-1, §1, item 1", ""},
		"unchanged section":    {"ADR-1, §3", ""},
		"inner section":        {"ADR-1, §1.1", inner + "  a:1\n"},
		"section around":       {"ADR-1, §1", item + "  a:1\n\n" + inner + "  a:1\n"},
		"removed":              {"ADR-1, §2", "a:1: ADR-1, §2: no such section\n\n" + removed + "  a:1\n"},
		"document":             {"\nADR-1", whole + "  a:2\n"},
		"all in order":         {"ADR-1\nADR-1, §1.1\nADR-1, §1, item 2", item + "  a:3\n\n" + inner + "  a:2\n\n" + whole + "  a:1\n"},
		"one line once":        {"ADR-1, §1.1, ADR-1, §1.1\nADR-1, §1.1", inner + "  a:1\n  a:2\n"},
		"two points of a line": {"ADR-1, §1, item 2 and §1.1", item + "  a:1\n\n" + inner + "  a:1\n"},
		"problem of form":      {"ADR-1 v.2, §1.1", "a:1: ADR-1: a reference must not contain a version\n"},
		"range":                {"ADR-1, §1.1-2", "a:1: ADR-1, §1.1: a range is not allowed, name every point\n"},
		"item list":            {"ADR-1, §1, item 2, 3", "a:1: ADR-1, §1, item 2: write several items as \"items 1 and 2\"\n"},
		"wrong, not affected":  {"ADR-1, §1, item 9", "a:1: ADR-1, §1, item 9: no such item\n"},
		"other document":       {"ADR-2, §1.1 ADR-2", ""},
		"nothing":              {"", ""},
	} {
		assert.Equal(t, c.want, reported(t, before, after, "a", c.code), name)
	}

	// Without a comparison there are no groups.
	const all = "ADR-1, ADR-1, §1, item 2, ADR-1, §1.1"
	assert.Empty(t, reported(t, "", after, "a", all))
	assert.Empty(t, reported(t, after, after, "a", all))
	assert.Equal(t, "a:1: ADR-1: no such document\n", reported(t, before, "", "a", "ADR-1"))
}

func TestGroupFiles_SRD001_T8(t *testing.T) {
	const code = "package a\n\n// F follows ADR-1, §1.1.\nfunc F() {}\n\n// ADR-1, §1.1\n"

	assert.Equal(t, inner+"  z.go:3  func F\n  z.go:6\n\n"+inner+"  b.sql:3\n  b.sql:6\n\n"+
		inner+"  bad.go:1\n\n"+inner+"  bad.go:1\n\n",
		reported(t, before, after, "z.go", code, "b.sql", code, "bad.go", "ADR-1, §1.1", "bad.go", "ADR-1, §1.1"))
}

func TestGroupRows_SRD001_T8(t *testing.T) {
	const (
		table = "# ADR-1: A\n\n## 1. T\n\n| N |\n|---|\n| Gate |\n"
		more  = table + "| Gate G0 |\n"
	)

	section := "ADR-1, §1: changed\n- ## 1. T\n-\n- | N |\n- |---|\n- [row Gate]\n- [row Gate G0]\n" +
		"+ ## 1. T\n+\n+ | N |\n+ |---|\n+ [row Gate]\n"

	assert.Equal(t, "a:1: ADR-1, §1, row Gate G0: no such row\n\n"+
		"ADR-1, §1, row Gate G0: removed\n- | Gate G0 |\n  a:1\n",
		reported(t, more, table, "a", "ADR-1, §1, row Gate G0"))
	assert.Empty(t, reported(t, more, table, "a", "ADR-1, §1, row Gate"))
	assert.Equal(t, section+"  a:1\n\nADR-1, §1, row Gate G0: removed\n- | Gate G0 |\n  a:1\n",
		reported(t, more, table, "a", "ADR-1, §1"))
}

// A new section affects a reference to the document and nothing else.
func TestNewSection_SRD001_T8(t *testing.T) {
	assert.Equal(t, whole+"  a:1\n",
		reported(t, before, before+"\n## 4. New\n", "a", "ADR-1\nADR-1, §1"))
}

func TestWindowsLines_SRD001_T8(t *testing.T) {
	assert.Equal(t, "ADR-1, §1, item 1: changed\n- a\n-   b\n+ a\n+   c\n  a:1\n",
		reported(t, "# ADR-1: A\r\n\r\n## 1. T\r\n\r\n1. a\r\n  b\r\n", "# ADR-1: A\r\n\r\n## 1. T\r\n\r\n1. a\r\n  c\r\n",
			"a", "ADR-1, §1, item 1"))
}
