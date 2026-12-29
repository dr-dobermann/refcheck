package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func unreferencedExample(t *testing.T) {
	t.Helper()
	write(t, map[string]string{
		"doc.md": "# ADR-01: Retries\n\n## 1. Rules\n\n| ID | Rule |\n|---|---|\n| R-1 | a |\n| R-2 | b |\n\n" +
			"## 3. Same\n\n## 3. Same\n",
		"t.md":    "| Case | Source |\n|---|---|\n| a | ADR-01, §1, row `R-1` |\n| b | **ADR-01**, §1 and §9 |\n",
		"old.md":  "# ADR-01: Retries\n\n## 1. Rules\n\n| ID | Rule |\n|---|---|\n| R-0 | z |\n| R-1 | a |\n",
		"prev.md": "# ADR-01: Retries\n\n## 1. Rules\n\n| ID | Rule |\n|---|---|\n| R-1 | z |\n| R-2 | b |\n",
		"own.md":  "# ADR-01: Retries\n\n## 1. Rules\n\n1. a\n2. See ADR-01, §1, item 1.\n",
		"r1.md":   "ADR-01, §1, row R-1",
		"r2.md":   "ADR-01, §1, row R-2",
	})
	require.NoError(t, os.Mkdir("dir", 0o700))
}

func TestUnreferenced_SRD003_T8(t *testing.T) {
	unreferencedExample(t)

	const (
		wrong  = "t.md:4: ADR-01, §9: no such section\n\n"
		first  = "ADR-01, §1, row R-1: no reference\n"
		second = "ADR-01, §1, row R-2: no reference\n"
		failed = "refcheck: read dir: is a directory\n" +
			"refcheck: the points without a reference are not listed: 1 of 3 files could not be checked\n"
	)

	for _, c := range []struct {
		args           string
		stdout, stderr string
		code           int
	}{
		{"-new doc.md t.md", wrong + second + "\n", "", 1},
		{"-new doc.md r1.md", second + "\n", "", 0},
		{"-new doc.md r2.md r1.md", "", "", 0},
		{"-new doc.md", first + second + "\n", "", 0},
		{"-old doc.md -new doc.md r2.md", first + "\n", "", 0},
		{"-old old.md -new doc.md", first + second + "\n", "", 0},
		{"-old prev.md -new doc.md r1.md", "ADR-01, §1, row R-1: changed\n- | R-1 | z |\n+ | R-1 | a |\n  r1.md:1\n\n" +
			second + "\n", "", 0},
		{"-v -new doc.md r1.md t.md", "r1.md: nothing to report\n" + wrong + second + "\n" +
			"Files: 2 processed, 1 with findings (1 with wrong references), 0 failed\n", "", 1},
		{"-v -new doc.md t.md dir r1.md", wrong + "r1.md: nothing to report\n" +
			"Files: 3 processed, 1 with findings (1 with wrong references), 1 failed\n", failed, 2},
	} {
		code, stdout, stderr := call(append([]string{"-unreferenced", "§1, rows"}, strings.Fields(c.args)...)...)
		assert.Equal(t, c.code, code, c.args)
		assert.Equal(t, c.stdout, stdout, c.args)
		assert.Equal(t, c.stderr, stderr, c.args)
	}
}

func TestUnreferencedArguments_SRD003_T8(t *testing.T) {
	unreferencedExample(t)

	for want, args := range map[string][]string{
		`invalid value "" for flag -unreferenced: empty value`:              {"-unreferenced", "", "-new", "doc.md"},
		`invalid value "rows" for flag -unreferenced: given twice`:          {"-unreferenced", "rows", "-unreferenced", "rows", "-new", "doc.md"},
		"flag needs an argument: -unreferenced":                             {"-new", "doc.md", "-unreferenced"},
		"-unreferenced needs -new":                                          {"-unreferenced", "rows", "-old", "doc.md"},
		"neither -old nor -new is given":                                    {"-unreferenced", "rows"},
		"neither -old nor -new is given ":                                   {"-unreferenced", "rows", "-id", "RFC-[0-9]+"},
		"neither -old nor -new is given  ":                                  {"-unreferenced", "rows", "-section", "[0-9]+"},
		"neither -old nor -new is given   ":                                 {"-unreferenced", "-new", "doc.md"},
		`ParseScope: invalid scope "§x, rows": no section before the comma`: {"-unreferenced", "§x, rows", "-new", "doc.md"},
		`ParseScope: invalid scope "row": the kind is not sections, items, rows or points`: {
			"-unreferenced", "row", "-new", "doc.md",
		},
	} {
		code, stdout, stderr := call(args...)
		assert.Equal(t, 2, code, args)
		assert.Empty(t, stdout, args)
		assert.Equal(t, "refcheck: "+strings.TrimSpace(want)+"\n\n"+usage, stderr, args)
	}

	// The references of the document itself count.
	code, stdout, stderr := call("-unreferenced", "items", "-new", "own.md", "own.md")
	assert.Equal(t, 0, code)
	assert.Equal(t, "ADR-01, §1, item 2: no reference\n\n", stdout)
	assert.Empty(t, stderr)

	// The errors of the scope come before any file is read.
	for scope, want := range map[string]string{
		"§9, rows":  "ADR-01, §9: no such section",
		"§3, rows":  "ADR-01, §3: the place is ambiguous, refer to the document",
		"§1, items": "nothing to list in ADR-01: §1, items",
	} {
		code, stdout, stderr := call("-unreferenced", scope, "-new", "doc.md", "t.md", "dir")
		assert.Equal(t, 2, code, scope)
		assert.Empty(t, stdout, scope)
		assert.Equal(t, "refcheck: "+want+"\n", stderr, scope)
	}

	// The form of a section holds for the scope too.
	write(t, map[string]string{"doc.md": "# RFC-1: A\n\n## 1-2. B\n\n1. a\n"})
	code, stdout, stderr = call("-id", "RFC-[0-9]+", "-section", "[0-9]+-[0-9]+", "-unreferenced", "§1-2, items", "-new", "doc.md")
	assert.Equal(t, 0, code)
	assert.Equal(t, "RFC-1, §1-2, item 1: no reference\n\n", stdout)
	assert.Empty(t, stderr)
}
