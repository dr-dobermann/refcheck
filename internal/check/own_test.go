package check

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The document checks itself, whatever the path to it is.
func TestDocumentItself_SRD003_T5(t *testing.T) {
	const (
		head  = "# ADR-1: A\n\n| ID | ADR-1 |\n|---|---|\n\n"
		after = head + "## 1. B\n\nnew\n\n## 2. C\n\nSee ADR-1, §1 and ADR-1, §9.\n"
	)

	r := rules(t, head+"## 1. B\n\nold\n\n## 2. C\n\nSee ADR-1, §1 and ADR-1, §9.\n", after)
	require.NoError(t, os.Symlink("new.md", "symlink.md"))
	require.NoError(t, os.Link("new.md", "link.md"))
	write(t, "copy.md", after)

	full, err := filepath.Abs("new.md")
	require.NoError(t, err)

	check := func(path, document string) string {
		var out writer

		_, err := Run(r, []string{path}, Options{Reports: &out, Failures: log.New(io.Discard, "", 0), Document: document})
		require.NoError(t, err)

		return out.text.String()
	}

	for _, path := range []string{"new.md", "./new.md", full, "symlink.md", "link.md"} {
		assert.Equal(t, path+":12: ADR-1, §9: no such section\n\n"+section+"  "+path+":12\n\n", check(path, "new.md"))
		assert.NotContains(t, check("new.md", path), "ADR-1: changed", path)
	}

	for _, c := range [][2]string{{"copy.md", "new.md"}, {"new.md", ""}, {"old.md", "new.md"}} {
		assert.Contains(t, check(c[0], c[1]), "ADR-1: changed\n  "+c[0]+":1\n  "+c[0]+":3\n", c)
	}
}

// The identifier of the title is no reference, whatever follows it.
func TestTitle_SRD003_T5(t *testing.T) {
	for _, c := range []struct{ before, title, want string }{
		{"", "# ADR-1: V2 rollout", ""},
		{"", "# ADR-1: §2 of the law", ""},
		{"", "# ADR-1: Appendix 1", ""},
		{"", "# ADR-1: item 3", ""},
		{"", "# **ADR-1**: v.2", ""},
		{"", "ADR-1: V2\nrollout\n===", ""},
		{"See ADR-1 v.1.\n\n", "# ADR-1: V2", "new.md:1: ADR-1: a reference must not contain a version\n\n"},
		{"", "# ADR-1: V2, see ADR-1 v.1", "new.md:1: ADR-1: a reference must not contain a version\n\n"},
		{"ADR-2 v.1\n\n", "# ADR-1: V2 and ADR-1, §9", "new.md:3: ADR-1, §9: no such section\n\n"},
		{"", `# ADR\-1: see ADR-1, §9`, "new.md:1: ADR-1, §9: no such section\n\n"},
		{"", "# _ADR-1_: V2, see ADR-1, §9", "new.md:1: ADR-1, §9: no such section\n\n"},
		{"", "# [**`ADR-1`**](a.md): V2, see ADR-1, §9", "new.md:1: ADR-1, §9: no such section\n\n"},
		{"", "# ADR-1: V2\n\n# ADR-1: V2", "new.md:3: ADR-1: a reference must not contain a version\n\n"},
	} {
		text := c.before + c.title + "\n\n## 1. B\n"
		r := rules(t, "", text)
		write(t, "copy.md", text)

		run := func(path string) string {
			var out writer

			_, err := Run(r, []string{path}, Options{Reports: &out, Failures: log.New(io.Discard, "", 0), Document: "new.md"})
			require.NoError(t, err)

			return out.text.String()
		}

		assert.Equal(t, c.want, run("new.md"), text)
		// In another file it is a reference like any other.
		assert.Contains(t, run("copy.md"), "copy.md:", text)
	}
}

func TestDocumentPath_SRD003_T9(t *testing.T) {
	_, err := Run(rules(t, "", doc), nil, Options{Reports: io.Discard, Failures: log.Default(), Document: "absent.md"})
	assert.ErrorContains(t, err, "Run: document: stat absent.md: ")
}
